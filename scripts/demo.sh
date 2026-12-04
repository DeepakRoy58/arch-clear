#!/usr/bin/env bash
# Demo mode script for arch-clear
# Builds the frontend and binary if stale, then runs in demo mode

set -euo pipefail

echo "=== arch-clear Demo Mode ==="

# Build frontend if needed
echo "Checking frontend build..."
cd frontend
if [ ! -d "dist" ] || [ -z "$(ls -A dist 2>/dev/null)" ]; then
    echo "Frontend not built, building..."
    npm install --legacy-peer-deps >/dev/null 2>&1
    npm run build 2>&1 | tail -1
fi
cd ..

# Build binary if needed
if [ ! -f "arch-clear" ] || [ ! -f "arch-clear.appimage" ]; then
    echo "Building binary..."
    go build -tags webkit2_41 -o arch-clear ./...
fi

# Run in demo mode
echo "Running in demo mode (ARCH_CLEAR_DEMO=1)..."
ARCH_CLEAR_DEMO=1 timeout 180 ./arch-clear 2>&1 || true

# Clean up any remaining processes
pkill -x arch-clear 2>/dev/null || true

echo "Demo mode complete."
