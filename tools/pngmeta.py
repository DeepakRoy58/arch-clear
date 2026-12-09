#!/usr/bin/env python3
"""List or strip metadata chunks from png files, standard library only."""
import argparse
import struct
import sys
import zlib

STRIPPED = {b"tEXt", b"zTXt", b"iTXt", b"eXIf", b"tIME"}


def chunks(data):
    if data[:8] != b"\x89PNG\r\n\x1a\n":
        raise ValueError("not a png")
    pos = 8
    while pos < len(data):
        length = struct.unpack(">I", data[pos:pos + 4])[0]
        kind = data[pos + 4:pos + 8]
        body = data[pos + 8:pos + 8 + length]
        yield kind, body
        pos += 12 + length


def check(path):
    with open(path, "rb") as handle:
        data = handle.read()
    found = [kind.decode("ascii", "replace") for kind, _ in chunks(data) if kind in STRIPPED]
    return found


def strip(path):
    with open(path, "rb") as handle:
        data = handle.read()
    out = bytearray(b"\x89PNG\r\n\x1a\n")
    for kind, body in chunks(data):
        if kind in STRIPPED:
            continue
        out += struct.pack(">I", len(body)) + kind + body
        out += struct.pack(">I", zlib.crc32(kind + body) & 0xFFFFFFFF)
    with open(path, "wb") as handle:
        handle.write(out)


def main():
    parser = argparse.ArgumentParser()
    group = parser.add_mutually_exclusive_group(required=True)
    group.add_argument("--check", nargs="+")
    group.add_argument("--strip", nargs="+")
    args = parser.parse_args()
    status = 0
    for path in args.check or args.strip:
        if args.check:
            found = check(path)
            print(f"{path}: {' '.join(found) if found else 'no metadata'}")
            if found:
                status = 1
        else:
            strip(path)
            print(f"{path}: stripped")
    return status


if __name__ == "__main__":
    sys.exit(main())
