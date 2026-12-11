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

## Automated live integration

The same opt-in suite runs on a developer machine and on GitHub Actions. It verifies the official BWS executable before building a temporary CLI. Enable it only against two disposable projects named `bwsenv-ci-primary` and `bwsenv-ci-isolation`. The writer must have read-write access to both and the reader must have read-only access to the primary project only. The suite verifies the exact account scope before making changes.

Supply the five settings below through your secret manager or CI. Set tokens as GitHub environment secrets and the remaining settings as variables in the `bwsenv-live` environment.

| Setting | Purpose |
|---|---|
| `BWS_LIVE_WRITER_TOKEN` | Writer machine access token |
| `BWS_LIVE_READER_TOKEN` | Reader machine access token |
| `BWS_LIVE_PRIMARY_PROJECT_ID` | Primary project UUID |
| `BWS_LIVE_ISOLATION_PROJECT_ID` | Isolation project UUID |
| `BWS_LIVE_REGION` | `us` or `eu` |

With official BWS on PATH, save the settings in a private, shell-compatible `~/.bwsenv-live.env` file that you created and trust. Then run from the repository root using Make and Bash:

    make test-live

Use `make test-live LIVE_ENV=/path/to/private.env` for another file or `make test-live LIVE_ENV=` if the settings are already exported. Keep the file outside the repository. This target creates and deletes fixtures in the disposable projects.

Manually dispatch the live workflow on `main` to validate the commit you intend to tag. Its GitHub environment allows only `main`. The workflow uses checksum-pinned BWS 2.1.0 on Linux, macOS and Windows.

Pull requests run the offline suite, lint, CodeQL and the three-platform build matrix. Pushes to `main` run offline verification, a Linux smoke test, lint and CodeQL. The release tag workflow builds all five distribution targets.

Every run uses fresh namespaces. Cleanup deletes only exact fixture keys from the two verified projects and checks for leftovers. If the job is terminated before cleanup, use its reported fixture namespace to identify its app keys and the shared key named `shared__LIVE_<UPPERCASE_SUFFIX>`. Bitwarden retains deleted secrets in Trash for 30 days. [Bitwarden secret deletion](https://bitwarden.com/help/secrets/#delete-a-secret) The live suite logs sanitized field names and fixed diagnostics. It does not publish raw Bitwarden responses or dotenv files.
