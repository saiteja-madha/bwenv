# Testing

The default suites use fake BWS subprocesses, a fake native keychain and offline distribution fixtures. They verify strict schemas, trust invalidation, metadata locking, masked-input command wiring, headless credential isolation and sanitized diagnostics. They require no Bitwarden token, project or installed BWS.

    make verify
    make test-race
    make lint
    make shellcheck
    make build-all

`make compat` checks official BWS help and version using an installed executable. These calls require no credentials and make no Bitwarden requests. The check covers the adapter's project listing and secret subprocess contract. CI runs Go tests on Linux, macOS and Windows. A cross-build verifies compilation for the other release targets.

Native keychain integration can be checked on each platform with a disposable credential alias and isolated Bitwarden resources. Any live test requires explicit authorization.

## Maintainer acceptance with Bitwarden

Use a disposable project and a machine account restricted to it. Create fictional names and values only. After installing official BWS and the locally built bwsenv, authenticate with `setup` or supply `BWS_ACCESS_TOKEN` and `BWS_PROJECT_ID` externally.

1. Run `doctor` and `app list` to check authentication and project discovery.
2. Run `init` in a disposable app directory. Compare a fictional dotenv file with `diff` and review `push --dry-run`.
3. If the account and project are explicitly authorized for writes, run `push` and confirm `list` shows names only. Use `pull --file .env.test` within that disposable directory to verify a local round trip.
4. Use `validate --requirements .env.example` with a names-only example. Launch `run --` with a command that asserts presence and absence without printing values. Check the command's exit code on the intended platforms.

Production projects are unnecessary for acceptance. Keep emitted dotenv files and tokens out of Git.
