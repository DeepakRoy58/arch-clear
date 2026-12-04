"""Generate grain tile for the ink design system."""
import struct
import zlib
import os

# Generate a 128x128 grain tile with 3% opacity
width, height = 128, 128
pixels = bytearray(width * height)

import random
random.seed(42)
for i in range(width * height):
    pixels[i] = random.randint(0, 255)

# Add some structure - low-frequency noise
for i in range(0, width, 16):
    for j in range(0, height, 16):
        val = random.randint(0, 100)
        for di in range(16):
            for dj in range(16):
                if i + di < width and j + dj < height:
                    pixels[i + di + (j + dj) * width] = min(255, pixels[i + di + (j + dj) * width] + val)

# Compress with zlib (like PNG)
raw_data = bytes(pixels)
compressed = zlib.compress(raw_data)

# Write as raw binary (the grain tile)
tile_path = os.path.join(os.path.dirname(__file__), '..', 'packaging', 'grain.tile')
os.makedirs(os.path.dirname(tile_path), exist_ok=True)
with open(tile_path, 'wb') as f:
    f.write(struct.pack('>HH', width, height))
    f.write(compressed)

print(f"Generated grain tile: {width}x{height}, compressed size: {len(compressed)} bytes")
