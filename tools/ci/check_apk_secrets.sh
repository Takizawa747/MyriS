#!/usr/bin/env bash
# Unpack every APK under a directory and fail if anything in it looks like a secret.
# Usage: check_apk_secrets.sh <directory-with-apks>
set -euo pipefail

root="${1:?usage: check_apk_secrets.sh <directory-with-apks>}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

patterns=(
  'gsk_[A-Za-z0-9]{20,}'                   # Groq API keys
  '-----BEGIN [A-Z ]*PRIVATE KEY-----'     # PEM private keys
  'AKIA[0-9A-Z]{16}'                       # AWS access key IDs
  'gh[pousr]_[A-Za-z0-9]{36,}'             # GitHub tokens
  'github_pat_[A-Za-z0-9_]{50,}'           # GitHub fine-grained tokens
  'xox[abprs]-[A-Za-z0-9-]{10,}'           # Slack tokens
  'AIza[0-9A-Za-z_-]{35}'                  # Google API keys
)

count=0
failed=0
while IFS= read -r -d '' apk; do
  count=$((count + 1))
  name="$(basename "$apk")"
  dir="$work/$count"
  mkdir -p "$dir"
  unzip -q -o "$apk" -d "$dir"
  for pattern in "${patterns[@]}"; do
    if matches="$(grep -a -r -E -l -e "$pattern" "$dir")"; then
      echo "::error::$name contains text matching a secret pattern: $pattern"
      echo "$matches" | sed "s|$dir/|  $name: |"
      failed=1
    fi
  done
done < <(find "$root" -name '*.apk' -print0)

if [ "$count" -eq 0 ]; then
  echo "::error::No APK found under $root"
  exit 1
fi
if [ "$failed" -ne 0 ]; then
  exit 1
fi
echo "No secret patterns found in $count APK(s)."
