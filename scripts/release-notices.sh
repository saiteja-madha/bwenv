#!/usr/bin/env bash
set -euo pipefail

destination="${1:-dist/THIRD-PARTY-NOTICES.txt}"
tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
for target in linux/amd64 darwin/arm64 windows/amd64; do
  GOOS="${target%/*}" GOARCH="${target#*/}" CGO_ENABLED=0 go list -deps \
    -f '{{with .Module}}{{if not .Main}}{{.Path}}{{"\t"}}{{.Version}}{{"\t"}}{{.Dir}}{{end}}{{end}}' .
done | LC_ALL=C sort -u >"$tmp"

{
  cat LICENSE
  goroot="$(go env GOROOT)"
  printf '\nGo standard library\n\n'
  cat "$goroot/LICENSE"
  if [[ -f "$goroot/PATENTS" ]]; then
    cat "$goroot/PATENTS"
  fi
  while IFS=$'\t' read -r module version directory; do
    [[ -n "$module" ]] || continue
    printf '\n%s %s\n\n' "$module" "$version"
    found=false
    for notice in "$directory"/LICENSE* "$directory"/LICENCE* "$directory"/NOTICE* "$directory"/PATENTS*; do
      if [[ -f "$notice" ]]; then
        cat "$notice"
        printf '\n'
        found=true
      fi
    done
    if [[ "$found" != true ]]; then
      printf 'No license or notice file found for %s\n' "$module" >&2
      exit 1
    fi
  done <"$tmp"
} >"$destination"
