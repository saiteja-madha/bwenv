#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
checksums="$tmp/checksums.txt"
formula="$tmp/bwsenv.rb"

for asset in \
  bwsenv-darwin-amd64 \
  bwsenv-darwin-arm64 \
  bwsenv-linux-amd64 \
  bwsenv-linux-arm64; do
  printf '%064d  %s\n' 1 "$asset" >>"$checksums"
done

"$root/scripts/render-homebrew-formula.sh" v9.8.7 "$checksums" "$formula"
ruby -c "$formula" >/dev/null
grep -Fq 'version "9.8.7"' "$formula"
grep -Fq '/v9.8.7/bwsenv-darwin-arm64' "$formula"

if "$root/scripts/render-homebrew-formula.sh" v9.8.7 /dev/null "$formula" >/dev/null 2>&1; then
  printf 'formula renderer accepted missing checksums\n' >&2
  exit 1
fi

if "$root/scripts/render-homebrew-formula.sh" v2.0.0-alpha.1 "$checksums" "$formula" >/dev/null 2>&1; then
  printf 'stable formula renderer accepted a prerelease tag\n' >&2
  exit 1
fi

ruby -c "$root/Formula/bwsenv.rb" >/dev/null
