# Secrets and runtime execution

After [configuration](configuration.md), list applications and the selected app's secret names. Use `--json` for structured metadata.

    bwsenv app list
    bwsenv list --json
    bwsenv set DATABASE_URL
    bwsenv get DATABASE_URL
    bwsenv unset DATABASE_URL

Set accepts masked terminal input or exact standard input with `--stdin`. For example, `printf '%s' "$DATABASE_URL" | bwsenv set DATABASE_URL --stdin` sends the bytes without an added newline. Empty input and trailing newlines are significant. Get explicitly reveals a value. Its default output is the raw value without an added newline. Unset requires confirmation or `--yes`.

**Write exposure.** The official BWS executable accepts create and edit values as process arguments. Masked input and stdin keep the value out of the bwsenv command line. The BWS subprocess argument can still be visible to local process inspection. [Official BWS CLI](https://bitwarden.com/help/secrets-manager-cli/)

## Shared values

Enable shared values with `include_shared = true` in trusted local configuration or override the preference with `--include-shared=true` or `--include-shared=false`. When both namespaces define the same key, the app value wins. Use `list --shared`, `get KEY --shared`, `set KEY --shared`, or `unset KEY --shared` to target the shared namespace explicitly. Ordinary mutations operate only on app-owned keys.

## Launch an application

    bwsenv run -- npm run dev
    bwsenv run --only DATABASE_URL,PORT -- npm run dev
    bwsenv run --exclude DEBUG -- npm run dev
    bwsenv run --clean -- /usr/bin/printenv PORT
    bwsenv run --shell sh -- 'printf "%s\n" "$PORT" | cat'

Direct execution preserves command arguments, the working directory and standard streams. Give `--shell` one quoted command string. POSIX-style shells use `-c`, PowerShell uses `-Command`, and Windows cmd uses `/d /s /c`. Shell expansion runs only when a shell is explicitly selected. The wrapper returns the child's exit status. On Unix a signal termination returns 128 plus the signal number. Windows console interrupts use the normal shared console behavior.

Filters select injected keys by their stored key spelling. A key named in either filter must be available. Exclusions take precedence when both filters name a key. An excluded variable may still exist in the inherited environment. Use `--clean` to start without inherited variables except Windows `SYSTEMROOT`. Executable resolution uses the invoking environment before project secrets are loaded. Windows rejects case-insensitive collisions between selected keys. Keys that can control executable startup (`LD_*`, `DYLD_*`, `NODE_OPTIONS`, `BASH_ENV` and `ENV`) are rejected when selected for injection, regardless of case. Use `--exclude` to skip an existing key.

The runtime removes every case variant of `BWS_ACCESS_TOKEN` and entries whose entire value equals the active token. The child can read its injected values, so launch commands you trust. Environment filtering provides no OS isolation.

For direct use, supply the token through your secret manager or CI environment and provide the physical project UUID and namespace.

    bwsenv run --project-id "$BWS_PROJECT_ID" --app my-app -- npm run dev

Use `--no-local` to ignore repository configuration. Runtime injection does not access dotenv files.
