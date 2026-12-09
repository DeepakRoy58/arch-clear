import os
import struct
import tempfile
import unittest
import zlib

import pngmeta


def make_png(extra=b""):
    def chunk(kind, body):
        return struct.pack(">I", len(body)) + kind + body + struct.pack(">I", zlib.crc32(kind + body) & 0xFFFFFFFF)

    raw = b"\x00" + bytes([10, 20, 30])
    return (
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", struct.pack(">IIBBBBB", 1, 1, 8, 2, 0, 0, 0))
        + extra
        + chunk(b"IDAT", zlib.compress(raw))
        + chunk(b"IEND", b"")
    )


class PngMetaTest(unittest.TestCase):
    def test_table(self):
        cases = [
            ("clean png", b"", []),
            ("text chunk", struct.pack(">I", 13) + b"tEXt" + b"Comment\x00hi" + struct.pack(">I", zlib.crc32(b"tEXtComment\x00hi") & 0xFFFFFFFF), ["tEXt"]),
            ("time chunk", struct.pack(">I", 7) + b"tIME" + b"\x07\xe8\x01\x01\x00\x00\x00" + struct.pack(">I", zlib.crc32(b"tIME\x07\xe8\x01\x01\x00\x00\x00") & 0xFFFFFFFF), ["tIME"]),
        ]
        for name, extra, expected in cases:
            with self.subTest(name):
                with tempfile.NamedTemporaryFile(suffix=".png", delete=False) as handle:
                    handle.write(make_png(extra))
                    path = handle.name
                try:
                    self.assertEqual(pngmeta.check(path), expected)
                    if expected:
                        pngmeta.strip(path)
                        self.assertEqual(pngmeta.check(path), [])
                finally:
                    os.unlink(path)


if __name__ == "__main__":
    unittest.main()
