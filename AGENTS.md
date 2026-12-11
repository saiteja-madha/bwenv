# bwsenv agent guide

The [roadmap](docs/roadmap.md) tracks milestone scope. Work only on the requested milestone.

## Architecture

- `cmd/` owns Cobra commands and exit-code handling. Help, version and completion require only the bwsenv binary.
- `internal/bws/` is the sole Bitwarden I/O boundary. Use the official executable and keep subprocess errors free of upstream output and arguments.
- `internal/environment/` owns the strict app and key grammar, reserved shared namespace, duplicate detection and resolution.
- `internal/output/` renders supplied records.

## Development

Use feature branches off main for pull requests. Never push directly to main. Run `make verify`, `make test-race`, `make build-all`, `make lint`, `make shellcheck` and `make compat` when applicable. Use Windows cross-compilation for process changes.

Automated tests must run without Bitwarden credentials, service access or a real BWS executable. The separate compatibility check runs official help and version commands. Live tests require explicit authorization and isolated test resources.

Keep tokens, exported dotenv files and generated binaries out of Git. Do not tag or publish releases or rename the remote repository without authorization. Update the [documentation index](docs/README.md), relevant decision records and roadmap as the implementation changes.
