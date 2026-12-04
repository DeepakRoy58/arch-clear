#!/usr/bin/env bash
set -euo pipefail

terms_file=.agent/private-terms.txt
if [[ ! -s "$terms_file" ]]; then
  echo "fail: private terms file is missing"
  exit 1
fi

remote_url=$(git remote get-url origin)
repo_path=${remote_url#*github.com[:/]}
repo_path=${repo_path%.git}
repo_url="https://github.com/$repo_path"
failures=0

check_content() {
  local path=$1
  LC_ALL=C awk -v path="$path" -v terms_file="$terms_file" -v repo_url="$repo_url" '
    BEGIN {
      path = tolower(path)
      repo_url = tolower(repo_url)
      while ((getline term < terms_file) > 0) {
        term = tolower(term)
        if (length(term) > 0) terms[++term_count] = term
      }
    }
    {
      line = tolower($0)
      if (path == "readme.md") {
        if (line ~ /^#+[[:space:]]*install([[:space:]]|$)/) {
          in_install = 1
        } else if (line ~ /^#+[[:space:]]/) {
          in_install = 0
        }
        if (in_install) {
          location = index(line, repo_url)
          if (location > 0) {
            $0 = substr($0, 1, location - 1) "__repo_url__" substr($0, location + length(repo_url))
          }
        }
      }
      line = tolower($0)
      gsub(/\/home\/exampleuser/, "safe-home", line)
      if (line ~ /\/home\/[^\/[:space:]]+/) bad = 1
      if (line ~ /[[:alnum:]._%+-]+@[[:alnum:].-]+\.[[:alpha:]]{2,}/) bad = 1
      if (line ~ /gh[pousr]_[[:alnum:]_]{20,}|github_pat_[[:alnum:]_]{20,}/) bad = 1
      for (term_index = 1; term_index <= term_count; term_index++) {
        if (index(line, terms[term_index]) > 0) bad = 1
      }
    }
    END { exit bad ? 1 : 0 }
  '
}

check_path() {
  local path=$1
  local lower_path=${path,,}
  case "$lower_path" in
    *prompt*|*.png|*.jpg|*.jpeg|*.webp)
      case "$path" in
        packaging/arch-clear-256.png|packaging/arch-clear-64.png) ;;
        *)
          echo "fail: restricted file path: $path"
          failures=1
          ;;
      esac
      ;;
  esac
}

while IFS= read -r -d '' path; do
  check_path "$path"
  if [[ -f "$path" ]] && ! strings -a "$path" | check_content "$path"; then
    echo "fail: restricted content in tracked file: $path"
    failures=1
  fi
done < <(git ls-files -z)

while IFS= read -r -d '' path; do
  check_path "$path"
  if git cat-file -e ":$path" 2>/dev/null && ! git show ":$path" | strings -a | check_content "$path"; then
    echo "fail: restricted content in staged file: $path"
    failures=1
  fi
done < <(git diff --cached --name-only -z)

history_refs=()
while IFS= read -r ref; do
  history_refs+=("$ref")
done < <(git for-each-ref --format='%(refname)' refs/heads refs/remotes/origin refs/tags)

while IFS=' ' read -r object_id path; do
  [[ -n "$path" ]] || continue
  check_path "$path"
  [[ "$(git cat-file -t "$object_id")" == blob ]] || continue
  if ! git cat-file blob "$object_id" | strings -a | check_content "$path"; then
    echo "fail: restricted content in history: $path"
    failures=1
  fi
done < <(git rev-list --objects "${history_refs[@]}")

if [[ "$failures" -ne 0 ]]; then
  exit 1
fi

echo "pass: tracked files, staged files, and history contain no restricted data"
