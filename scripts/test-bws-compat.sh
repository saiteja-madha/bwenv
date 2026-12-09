#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
fake="$tmp/bws"

cat >"$fake" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
[[ -z "${BWS_ACCESS_TOKEN:-}" ]] || exit 2
case "$*" in
  --version) printf 'bws 2.1.0-test\n' ;;
  --help) printf '%s\n' '--output --color --access-token --config-file --profile BWS_ACCESS_TOKEN' ;;
  'project list --help')
    if [[ "${FAKE_BWS_BROKEN:-}" != "1" ]]; then
      printf 'bws project list\n'
    fi
    ;;
  'secret create --help') printf 'bws secret create <KEY> <VALUE> <PROJECT_ID> --note\n' ;;
  'secret delete --help') printf 'bws secret delete [SECRET_IDS]\n' ;;
  'secret edit --help') printf 'bws secret edit --key --value --note\n' ;;
  'secret list --help') printf 'bws secret list [PROJECT_ID]\n' ;;
  *) exit 2 ;;
esac
EOF
chmod +x "$fake"

BWS_ACCESS_TOKEN=fixture "$root/scripts/check-bws-compat.sh" "$fake" >/dev/null

if FAKE_BWS_BROKEN=1 "$root/scripts/check-bws-compat.sh" "$fake" >/dev/null 2>&1; then
  printf 'compatibility check accepted a missing project list command\n' >&2
  exit 1
fi
