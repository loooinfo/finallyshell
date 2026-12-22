"""Validate a Windows personal build and package it with provenance and hashes."""

import datetime
import hashlib
import json
import os
from pathlib import Path
import struct
import subprocess
import zipfile

version = os.environ["VERSION"]
source = os.environ["SOURCE_COMMIT"]
config = json.loads(Path("mygo.json").read_text())
assert config["version"] == version and "updates" not in config
assert subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip() == source
dist = Path("dist/windows-amd64")
for name in ("Finallyshell.exe", "ghostty-vt.dll"):
    data = (dist / name).read_bytes()
    assert data[:2] == b"MZ", name
    offset = struct.unpack_from("<I", data, 0x3C)[0]
    assert data[offset:offset + 4] == b"PE\0\0", name
    assert struct.unpack_from("<H", data, offset + 4)[0] == 0x8664, name
    assert struct.unpack_from("<H", data, offset + 24)[0] == 0x20B, name
    if name.endswith(".exe"):
        assert struct.unpack_from("<H", data, offset + 24 + 68)[0] == 2
        assert version.encode("utf-16le") in data
metadata = subprocess.check_output(["go", "version", "-m", str(dist / "Finallyshell.exe")], text=True)
assert all(key in metadata for key in ("GOOS=windows", "GOARCH=amd64", "mygo_noinspector"))

files = {name: (dist / name).read_bytes() for name in (
    "Finallyshell.exe", "ghostty-vt.dll", "LICENSE.txt", "THIRD_PARTY_LICENSES.txt",
)}
files.update({name: Path(name).read_bytes() for name in (
    "README.md", "README.zh-CN.md", "CHANGELOG.md", "LICENSE",
)})
hashes = {name: hashlib.sha256(data).hexdigest() for name, data in files.items()}
info = {
    "version": version,
    "release_kind": "preview" if os.environ.get("PRERELEASE") == "true" else "release",
    "source_commit": source,
    "source_branch": "custom",
    "upstream_release": os.environ["UPSTREAM_RELEASE"],
    "upstream_version_base": os.environ["UPSTREAM_VERSION_BASE"],
    "upstream_commit": os.environ["UPSTREAM_COMMIT"],
    "target": "windows/amd64",
    "built_at_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
    "updates": "disabled; manual download",
    "build_overrides": {"mygo.json": "release version; updates omitted"},
    "validation_url": os.environ.get("VALIDATION_URL", ""),
    "binary_metadata": metadata,
    "files_sha256": hashes,
}
files["BUILD_INFO.json"] = (json.dumps(info, ensure_ascii=False, indent=2) + "\n").encode()
upload = Path("upload")
upload.mkdir(exist_ok=True)
archive = upload / f"finallyshell-{version}-windows-amd64.zip"
with zipfile.ZipFile(archive, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=9) as package:
    for name, data in files.items():
        package.writestr(name, data)
with zipfile.ZipFile(archive) as package:
    assert package.testzip() is None
    assert set(package.namelist()) == set(files)
    for name, digest in hashes.items():
        assert hashlib.sha256(package.read(name)).hexdigest() == digest, name
digest = hashlib.sha256(archive.read_bytes()).hexdigest()
archive.with_suffix(archive.suffix + ".sha256").write_text(f"{digest}  {archive.name}\n")
print(f"Validated Windows x64 portable package: {archive}\nSHA-256: {digest}")
