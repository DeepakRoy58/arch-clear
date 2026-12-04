#!/usr/bin/env bash
# UI gate check for arch-clear
set -euo pipefail

errors=0

# Check frontend build
echo "Checking frontend build..."
if ! cd frontend && npm run build 2>&1 | grep -q 'built in'; then
    echo "FAIL: frontend build failed"
    errors=$((errors + 1))
fi
cd ..

# Check Go build
echo "Checking Go build..."
if ! go build -tags webkit2_41 ./... 2>&1 | grep -q 'BUILD SUCCESS'; then
    echo "FAIL: Go build failed"
    errors=$((errors + 1))
fi

# Check Go vet
echo "Checking Go vet..."
if ! go vet -tags webkit2_41 ./... 2>&1 | grep -q 'OK'; then
    echo "FAIL: Go vet failed"
    errors=$((errors + 1))
fi

# Check Go test
echo "Checking Go test..."
if ! go test ./... 2>&1 | grep -q 'ok'; then
    echo "FAIL: Go test failed"
    errors=$((errors + 1))
fi

echo "UI gate: $errors errors"
if [ "$errors" -gt 0 ]; then
    exit 1
fi
exit 0
