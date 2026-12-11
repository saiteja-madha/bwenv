# Contributing to bwsenv

Use Go as declared in `go.mod`. Check the [implementation roadmap](docs/roadmap.md) before changing the CLI.

    git clone https://github.com/saiteja-madha/bwsenv.git bwsenv
    cd bwsenv
    go mod download
    make verify
    make test-race
    make build-all

Use a feature branch and open a pull request against main. Describe user-visible behavior, test results and security or compatibility implications. Format Go files with `gofmt` and update relevant docs with behavior changes.

Use fixture data and the fake BWS subprocess for automated tests. Keep credentials, actual secrets and exported environments out of commits. See the [testing guide](docs/testing.md) for additional checks.

Contributions are licensed under the project's [MIT License](LICENSE).
