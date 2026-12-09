#!/usr/bin/env bash
set -euo pipefail

cd "${1:-dist}"
export LC_ALL=C
assets=(
  bwsenv-darwin-amd64
  bwsenv-darwin-arm64
  bwsenv-linux-amd64
  bwsenv-linux-arm64
  bwsenv-windows-amd64.exe
)
for asset in "${assets[@]}"; do
  [[ -f "$asset" && -s "$asset" && ! -L "$asset" ]] || {
    printf 'Missing or invalid release asset %s\n' "$asset" >&2
    exit 1
  }
done
tmp="$(mktemp .checksums.XXXXXXXX)"
trap 'rm -f "$tmp"' EXIT
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum "${assets[@]}" >"$tmp"
else
  shasum -a 256 "${assets[@]}" >"$tmp"
fi
chmod 0644 "$tmp"
mv -f "$tmp" checksums.txt
