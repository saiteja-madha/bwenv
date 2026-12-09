# Testing

The default suites use fake BWS subprocesses and offline distribution fixtures. They require no Bitwarden token, project or installed BWS.

    make verify
    make test-race
    make lint
    make shellcheck
    make build-all

`make compat` checks official BWS help and version using an installed executable. These calls require no credentials and make no Bitwarden requests. The check covers the adapter's project listing and secret subprocess contract. CI runs Go tests on Linux, macOS and Windows. A cross-build verifies compilation for the other release targets.

Any future live test requires explicit authorization and isolated disposable resources.
