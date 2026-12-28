"""Portable regressions for rejecting incompatible macOS native libraries."""

import importlib.util
from pathlib import Path
import struct
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("package_macos", Path(__file__).with_name("package-custom-macos.py"))
package = importlib.util.module_from_spec(spec)
spec.loader.exec_module(package)


class MachOTests(unittest.TestCase):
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


if __name__ == "__main__":
    unittest.main()
