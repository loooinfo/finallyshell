"""Validate the signed Apple Silicon app inside its DMG before publishing."""

import datetime
import hashlib
import json
import os
from pathlib import Path
import plistlib
import shutil
import struct
import subprocess
import tempfile


def validate_macho(path, filetype):
    with path.open("rb") as binary:
        header = binary.read(32)
    if len(header) != 32:
        raise ValueError(f"Truncated Mach-O header: {path}")
    magic, cpu, _, kind = struct.unpack_from("<4I", header)
    if (magic, cpu, kind) != (0xFEEDFACF, 0x0100000C, filetype):
        raise ValueError(f"Expected arm64 Mach-O type {filetype}: {path}")


def file_hashes(app):
    return {
        str(path.relative_to(app)): hashlib.sha256(path.read_bytes()).hexdigest()
        for path in sorted(app.rglob("*")) if path.is_file()
    }


def validate_app(app, config):
    with (app / "Contents/Info.plist").open("rb") as stream:
        plist = plistlib.load(stream)
    for key in ("CFBundleVersion", "CFBundleShortVersionString"):
        if plist[key] != config["version"]:
            raise ValueError(f"Wrong {key}: {plist[key]}")
    if plist["CFBundleIdentifier"] != config["identifier"]:
        raise ValueError("Wrong bundle identifier")
    binary = app / "Contents/MacOS" / plist["CFBundleExecutable"]
    validate_macho(binary, 2)
    validate_macho(app / "Contents/Resources/libghostty-vt.dylib", 6)
    if not os.access(binary, os.X_OK):
        raise ValueError("App executable has lost its executable permission")
    for name in ("LICENSE.txt", "THIRD_PARTY_LICENSES.txt", "README.md", "README.en.md", "CHANGELOG.md"):
        if not (app / "Contents/Resources" / name).read_bytes():
            raise ValueError(f"Empty resource: {name}")
    subprocess.run(["codesign", "--verify", "--deep", "--strict", str(app)], check=True)
    metadata = subprocess.check_output(["go", "version", "-m", str(binary)], text=True)
    if not all(key in metadata for key in ("GOOS=darwin", "GOARCH=arm64", "mygo_noinspector")):
        raise ValueError(f"Wrong Go build metadata: {metadata}")
    return metadata


def write_checksum(path):
    digest = hashlib.sha256(path.read_bytes()).hexdigest()
    Path(str(path) + ".sha256").write_text(f"{digest}  {path.name}\n")
    return digest


def verify_launch(app):
    with (app / "Contents/Info.plist").open("rb") as stream:
        executable = plistlib.load(stream)["CFBundleExecutable"]
    with tempfile.TemporaryFile() as log:
        process = subprocess.Popen([str(app / "Contents/MacOS" / executable)], stdout=log, stderr=log)
        try:
            try:
                status = process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                print("Mounted app started and stayed running for five seconds")
            else:
                log.seek(0)
                raise RuntimeError(f"App exited during launch ({status}): {log.read().decode(errors='replace')}")
        finally:
            if process.poll() is None:
                process.terminate()
                try:
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait()


def main():
    version = os.environ["VERSION"]
    source = os.environ["SOURCE_COMMIT"]
    config = json.loads(Path("mygo.json").read_text())
    if config["version"] != version or "updates" in config:
        raise ValueError("Personal build must use the release version and disable updates")
    if subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip() != source:
        raise ValueError("Source commit differs from release source")
    dist = Path("dist/darwin-arm64")
    app = dist / "Finallyshell.app"
    metadata = validate_app(app, config)
    hashes = file_hashes(app)
    image = dist / f"finallyshell-{version}-arm64.dmg"
    subprocess.run(["hdiutil", "verify", str(image)], check=True)
    # Inspect the shipped image, including signatures and executable permissions.
    with tempfile.TemporaryDirectory(prefix="finallyshell-dmg-") as mount:
        subprocess.run(["hdiutil", "attach", str(image), "-readonly", "-nobrowse", "-mountpoint", mount], check=True)
        try:
            installed = Path(mount) / app.name
            validate_app(installed, config)
            if file_hashes(installed) != hashes:
                raise ValueError("DMG app differs from the validated build")
            verify_launch(installed)
        finally:
            subprocess.run(["hdiutil", "detach", mount], check=True)
    upload = Path("upload")
    upload.mkdir(exist_ok=True)
    image = Path(shutil.copy2(image, upload / image.name))
    digest = write_checksum(image)
    info = {
        "version": version,
        "release_kind": "release",
        "source_commit": source,
        "source_branch": "custom",
        "upstream_release": os.environ["UPSTREAM_RELEASE"],
        "upstream_version_base": os.environ["UPSTREAM_VERSION_BASE"],
        "upstream_commit": os.environ["UPSTREAM_COMMIT"],
        "target": "darwin/arm64",
        "built_at_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "updates": "disabled; manual download",
        "signing": "ad hoc; not notarized",
        "build_overrides": {"mygo.json": "release version; updates omitted"},
        "validation_url": os.environ.get("VALIDATION_URL", ""),
        "binary_metadata": metadata,
        "app_files_sha256": hashes,
        "files_sha256": {image.name: digest},
    }
    # Keep provenance outside the app so its signature and DMG stay intact.
    provenance = Path(str(image) + ".build-info.json")
    provenance.write_text(json.dumps(info, ensure_ascii=False, indent=2) + "\n")
    write_checksum(provenance)
    print(f"Validated macOS arm64 DMG: {image}\nSHA-256: {digest}")


if __name__ == "__main__":
    main()
