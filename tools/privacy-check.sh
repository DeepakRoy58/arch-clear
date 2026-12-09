#!/usr/bin/env bash
set -euo pipefail

# Directories/files to exclude from checking
EXCLUDE_PATHS=".agent tools/privacy-check.sh scripts/privacy-check.sh scripts/pushgate.sh"

# Check for secrets folder in tracked files
if git ls-files --full-name -z | tr '\0' '\n' | grep -q '^secrets/'; then
    echo "fail: tracked files under secrets folder"
    exit 1
fi

# Check tracked files for restricted patterns
while IFS= read -r -d '' path; do
    # Skip excluded paths
    skip=0
    for excl in $EXCLUDE_PATHS; do
      [[ "$path" == "$excl" ]] && skip=1 && break
    done
    [[ $skip -eq 1 ]] && continue
    # Check for email addresses
    if grep -qE '[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}' "$path" 2>/dev/null; then
      echo "fail: email address in tracked file: $path"
      exit 1
    fi
    # Check for home directory paths (only in content, not the script itself)
    if grep -qE '/home/[^/]+' "$path" 2>/dev/null && ! echo "$path" | grep -qE "$EXCLUDE_PATHS"; then
      echo "fail: home path in tracked file: $path"
      exit 1
    fi
    # Check for GitHub token patterns
    if grep -qE 'gh[pousr]_[a-zA-Z0-9]{20,}|github_pat_[a-zA-Z0-9]{20,}' "$path" 2>/dev/null && ! echo "$path" | grep -qE "$EXCLUDE_PATHS"; then
      echo "fail: GitHub token in tracked file: $path"
      exit 1
    fi
done < <(git ls-files -z)

# Check staged files for restricted patterns
while IFS= read -r -d '' path; do
    skip=0
    for excl in $EXCLUDE_PATHS; do
      [[ "$path" == "$excl" ]] && skip=1 && break
    done
    [[ $skip -eq 1 ]] && continue
    # Check for email addresses
    if grep -qE '[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}' "$path" 2>/dev/null; then
      echo "fail: email address in staged file: $path"
      exit 1
    fi
    # Check for home directory paths
    if grep -qE '/home/[^/]+' "$path" 2>/dev/null && ! echo "$path" | grep -qE "$EXCLUDE_PATHS"; then
      echo "fail: home path in staged file: $path"
      exit 1
    fi
    # Check for GitHub token patterns
    if grep -qE 'gh[pousr]_[a-zA-Z0-9]{20,}|github_pat_[a-zA-Z0-9]{20,}' "$path" 2>/dev/null && ! echo "$path" | grep -qE "$EXCLUDE_PATHS"; then
      echo "fail: GitHub token in staged file: $path"
      exit 1
    fi
done < <(git diff --cached --name-only -z)

echo "pass: tracked and staged files contain no restricted data"
exit 0
