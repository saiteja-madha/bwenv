#!/usr/bin/env bash
set -euo pipefail

bws_bin="${1:-bws}"

command -v "$bws_bin" >/dev/null 2>&1 || {
  printf 'bws compatibility: executable not found: %s\n' "$bws_bin" >&2
  exit 1
}

require_text() {
  local output="$1"
  local expected="$2"
  local context="$3"
  if ! grep -Fq -- "$expected" <<<"$output"; then
    printf 'bws compatibility: %s is missing %s\n' "$context" "$expected" >&2
    exit 1
  fi
}

# Help and version are offline even when the caller uses Bitwarden.
unset BWS_ACCESS_TOKEN BWS_CONFIG_FILE BWS_PROFILE BWS_SERVER_URL
root_help="$("$bws_bin" --help)"
for option in --output --color --access-token --config-file --profile BWS_ACCESS_TOKEN; do
  require_text "$root_help" "$option" "global help"
done

project_help="$("$bws_bin" project list --help)"
require_text "$project_help" "project list" "project discovery"
for command in create delete edit list; do
  help="$("$bws_bin" secret "$command" --help)"
  require_text "$help" "secret $command" "secret help"
  case "$command" in
    create)
      for field in '<KEY>' '<VALUE>' '<PROJECT_ID>' --note; do
        require_text "$help" "$field" "secret create"
      done
      ;;
    edit)
      for field in --key --value --note; do
        require_text "$help" "$field" "secret edit"
      done
      ;;
    delete) require_text "$help" 'SECRET_IDS' "secret delete" ;;
    list) require_text "$help" 'PROJECT_ID' "secret list" ;;
  esac
done

printf 'bws compatibility: %s\n' "$("$bws_bin" --version)"
