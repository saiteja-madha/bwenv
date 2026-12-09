#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
for asset in bwsenv-{darwin,linux}-{amd64,arm64} bwsenv-windows-amd64.exe; do
  printf '%s\n' "$asset" >"$tmp/$asset"
done
"$root/scripts/release-checksums.sh" "$tmp"
(
  cd "$tmp"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum -c checksums.txt
  else
    shasum -a 256 -c checksums.txt
  fi
)
rm "$tmp/bwsenv-windows-amd64.exe"
if "$root/scripts/release-checksums.sh" "$tmp" >/dev/null 2>&1; then
  printf 'checksum generation accepted an incomplete release\n' >&2
  exit 1
fi
