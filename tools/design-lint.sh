#!/usr/bin/env bash
# Design lint check for v5 arch-clear
set -euo pipefail

errors=0

svelte_dir="frontend/src"

# Check for hex colors outside tokens.css
hex_outside=$(grep -rP '\B#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})' "$svelte_dir/" | grep -v 'tokens.css' | wc -l)
if [ "$hex_outside" -gt 0 ]; then
    echo "ERROR: $hex_outside hex colors outside tokens.css"
    errors=$((errors + 1))
fi

# Check for rgb/hsl outside tokens.css
rgb_outside=$(grep -rP '\brgb\(' "$svelte_dir/" | grep -v 'tokens.css' | wc -l)
hsl_outside=$(grep -rP '\bhsl\(' "$svelte_dir/" | grep -v 'tokens.css' | wc -l)
if [ "$((rgb_outside + hsl_outside))" -gt 0 ]; then
    echo "ERROR: $((rgb_outside + hsl_outside)) rgb/hsl outside tokens.css"
    errors=$((errors + 1))
fi

# Check for emoji using python
emoji_outside=$(python3 -c "
import os, re, sys
count = 0
for root, dirs, files in os.walk('$svelte_dir'):
    for f in files:
        if f.endswith('.svelte'):
            with open(os.path.join(root, f), 'r', errors='ignore') as fh:
                content = fh.read()
                count += len(re.findall(r'[\x1F300-\x1F9FF]', content))
print(count)
" 2>/dev/null)
if [ "$emoji_outside" -gt 0 ]; then
    echo "ERROR: $emoji_outside emoji found"
    errors=$((errors + 1))
fi

# Check for em dash
dash_count=$(grep -cP '—' "$svelte_dir"/*.svelte 2>/dev/null || echo 0)
if [ "$dash_count" -gt 0 ]; then
    echo "ERROR: $dash_count em dash found"
    errors=$((errors + 1))
fi

# Check for wrong fonts
font_errors=$(grep -rnP 'font-family' "$svelte_dir"/*.svelte 2>/dev/null | grep -vE 'inter|JetBrains' | wc -l)
if [ "$font_errors" -gt 0 ]; then
    echo "ERROR: $font_errors wrong font found"
    errors=$((errors + 1))
fi

# Check for pixel values off grid in svelte files
# Grid: 4, 8, 12, 16, 24, 32, 48
off_grid=$(grep -rnP 'padding|margin' "$svelte_dir"/*.svelte 2>/dev/null | grep -vE ':\s*(0|4|8|12|16|24|32|48)px' | wc -l)
if [ "$off_grid" -gt 0 ]; then
    echo "ERROR: $off_grid pixel values off grid"
    errors=$((errors + 1))
fi

echo "Design lint: $errors errors"
exit $errors
