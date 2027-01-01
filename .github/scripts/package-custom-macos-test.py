"""Portable regressions for rejecting incompatible macOS native libraries."""

import importlib.util
from pathlib import Path
import struct
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("package_macos", Path(__file__).with_name("package-custom-macos.py"))
package = importlib.util.module_from_spec(spec)
spec.loader.exec_module(package)


class MachOTests(unittest.TestCase):
    def test_intel_architecture_requires_explicit_target(self):
        with tempfile.TemporaryDirectory() as directory:
            binary = Path(directory) / "binary"
            binary.write_bytes(struct.pack("<8I", 0xFEEDFACF, 0x01000007, 0, 2, 0, 0, 0, 0))
            package.validate_macho(binary, 2, "amd64")
            with self.assertRaises(ValueError):
                package.validate_macho(binary, 2)

    def test_architecture_and_binary_kind(self):
        with tempfile.TemporaryDirectory() as directory:
            binary = Path(directory) / "binary"
            for cpu, kind, expected, valid in (
                (0x0100000C, 2, 2, True),
                (0x0100000C, 6, 6, True),
                (0x01000007, 2, 2, False),
                (0x01000007, 6, 6, False),
                (0x0100000C, 6, 2, False),
            ):
                with self.subTest(cpu=cpu, kind=kind, expected=expected):
                    binary.write_bytes(struct.pack("<8I", 0xFEEDFACF, cpu, 0, kind, 0, 0, 0, 0))
                    if valid:
                        package.validate_macho(binary, expected)
                    else:
                        with self.assertRaises(ValueError):
                            package.validate_macho(binary, expected)

    def test_corrupt_header(self):
        with tempfile.TemporaryDirectory() as directory:
            binary = Path(directory) / "binary"
            for data in (b"", b"MZ" + bytes(30), struct.pack(">8I", 0xFEEDFACF, 0x0100000C, 0, 2, 0, 0, 0, 0)):
                with self.subTest(header=data):
                    binary.write_bytes(data)
                    with self.assertRaises(ValueError):
                        package.validate_macho(binary, 2)


class StartupTests(unittest.TestCase):
    def test_native_arm_startup(self):
        with patch.object(package.platform, "machine", return_value="arm64"), patch.object(package, "verify_launch") as launch:
            host, result = package.verify_startup(Path("mounted.app"), {})
            launch.assert_called_once_with(Path("mounted.app"))
            self.assertEqual(host, "darwin/arm64")
            self.assertIn("passed", result["arm64"])

    def test_intel_requires_and_checks_native_app(self):
        with patch.object(package.platform, "machine", return_value="x86_64"), patch.dict(package.os.environ, {}, clear=True):
            with self.assertRaises(ValueError):
                package.verify_startup(Path("mounted.app"), {})
            with patch.dict(package.os.environ, {"MACOS_SMOKE_APP": "native.app"}), patch.object(package, "validate_app") as validate, patch.object(package, "verify_launch") as launch:
                host, result = package.verify_startup(Path("mounted.app"), {})
                validate.assert_called_once_with(Path("native.app"), {}, "amd64")
                launch.assert_called_once_with(Path("native.app"))
                self.assertEqual(host, "darwin/amd64")
                self.assertIn("not run", result["arm64"])
                validate.side_effect = ValueError("bad signature")
                launch.reset_mock()
                with self.assertRaises(ValueError):
                    package.verify_startup(Path("mounted.app"), {})
                launch.assert_not_called()


if __name__ == "__main__":
    unittest.main()
