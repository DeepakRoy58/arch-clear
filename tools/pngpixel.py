#!/usr/bin/env python3
"""Read a png with the standard library and sample pixels for the background gate."""
import json
import struct
import sys
import zlib


def read_png(path):
    with open(path, "rb") as handle:
        data = handle.read()
    if data[:8] != b"\x89PNG\r\n\x1a\n":
        raise ValueError("not a png")
    pos = 8
    idat = b""
    width = height = bitdepth = colortype = None
    while pos < len(data):
        length = struct.unpack(">I", data[pos:pos + 4])[0]
        ctype = data[pos + 4:pos + 8]
        chunk = data[pos + 8:pos + 8 + length]
        pos += 12 + length
        if ctype == b"IHDR":
            width, height, bitdepth, colortype, _, _, interlace = struct.unpack(">IIBBBBB", chunk)
            if bitdepth != 8 or interlace != 0:
                raise ValueError("only 8 bit non interlaced png is supported")
        elif ctype == b"IDAT":
            idat += chunk
        elif ctype == b"IEND":
            break
    raw = zlib.decompress(idat)
    channels = {0: 1, 2: 3, 4: 2, 6: 4}[colortype]
    stride = width * channels
    out = bytearray()
    prev = bytearray(stride)
    offset = 0
    for _ in range(height):
        filter_type = raw[offset]
        offset += 1
        line = bytearray(raw[offset:offset + stride])
        offset += stride
        for index in range(stride):
            left = line[index - channels] if index >= channels else 0
            up = prev[index]
            up_left = prev[index - channels] if index >= channels else 0
            if filter_type == 1:
                line[index] = (line[index] + left) & 255
            elif filter_type == 2:
                line[index] = (line[index] + up) & 255
            elif filter_type == 3:
                line[index] = (line[index] + ((left + up) // 2)) & 255
            elif filter_type == 4:
                p = left + up - up_left
                pa, pb, pc = abs(p - left), abs(p - up), abs(p - up_left)
                predictor = left if (pa <= pb and pa <= pc) else (up if pb <= pc else up_left)
                line[index] = (line[index] + predictor) & 255
        out += line
        prev = line
    return width, height, channels, bytes(out)


def pixel(image, x, y):
    width, height, channels, data = image
    x = max(0, min(width - 1, x))
    y = max(0, min(height - 1, y))
    index = (y * width + x) * channels
    return data[index], data[index + 1], data[index + 2]


def saturation(r, g, b):
    high, low = max(r, g, b), min(r, g, b)
    return 0 if high == 0 else (high - low) / high


def gate(path):
    image = read_png(path)
    width, height, _, _ = image
    top = pixel(image, width // 2, 40)
    lower = pixel(image, width // 2, 600)
    delta = sum(abs(a - b) for a, b in zip(top, lower)) / 3
    corners = [pixel(image, 1, 1), pixel(image, width - 2, 1), pixel(image, 1, height - 2), pixel(image, width - 2, height - 2)]
    corner_max = max(max(c) for c in corners)
    saturated = 0
    checked = 0
    band = 16
    for y in range(0, height, 4):
        for x in range(0, width, 4):
            on_frame = x < band or x >= width - band or y < band or y >= height - band
            if not on_frame:
                continue
            checked += 1
            r, g, b = pixel(image, x, y)
            # near black pixels are counted as neutral: the specified palette
            # itself has a slight blue cast below 32 levels.
            if max(r, g, b) >= 32 and saturation(r, g, b) > 0.12:
                saturated += 1
    return {
        "top": top,
        "lower": lower,
        "delta": round(delta, 1),
        "corner_max": corner_max,
        "corners": corners,
        "saturated": saturated,
        "checked": checked,
        "width": width,
        "height": height,
    }


if __name__ == "__main__":
    if len(sys.argv) == 2:
        print(json.dumps(gate(sys.argv[1])))
    elif len(sys.argv) == 4:
        result = pixel(read_png(sys.argv[1]), int(sys.argv[2]), int(sys.argv[3]))
        print(",".join(str(value) for value in result))
    else:
        print("usage: pngpixel.py file.png [x y]", file=sys.stderr)
        sys.exit(2)
