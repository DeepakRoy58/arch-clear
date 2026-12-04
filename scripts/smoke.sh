#!/usr/bin/env bash
# Smoke test for arch-clear
set -euo pipefail

echo "Running smoke test..."

# Check Go build
go build -tags webkit2_41 ./... >/dev/null 2>&1 && echo "  Go build: OK" || echo "  Go build: FAIL"

# Check Go vet
go vet -tags webkit2_41 ./... >/dev/null 2>&1 && echo "  Go vet: OK" || echo "  Go vet: FAIL"

# Check frontend build
cd frontend && npm run build >/dev/null 2>&1 && echo "  Frontend build: OK" || echo "  Frontend build: FAIL"

echo "Smoke test complete."
