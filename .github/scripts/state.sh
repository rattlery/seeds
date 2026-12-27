#!/usr/bin/env bash
set -euo pipefail
pkg=$1
version=$(jq -er .version "$pkg/package.json")
index=$(mktemp)
trap 'rm -f "$index"' EXIT
url="https://files.rattlery.com/index/github.com/rattlery/$pkg"
code=$(curl -sS --retry 3 -o "$index" -w '%{http_code}' "$url")
case "$code" in
  200) ;;
  404) : > "$index" ;;
  *) echo "::error::the index answered $code" >&2; exit 1 ;;
esac
jq -s . "$index" > /dev/null || { echo "::error::the index answer is not JSON" >&2; exit 1; }
published=false
if jq -se --arg v "$version" 'any(.[]; .vers == $v)' "$index" > /dev/null; then published=true; fi
signed=false
if [ -s "signatures/$pkg-$version.sig" ]; then signed=true; fi
printf 'version=%s\npublished=%s\nsigned=%s\n' "$version" "$published" "$signed"
