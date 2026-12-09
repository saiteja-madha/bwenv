# Architecture

See [ADR 0004](decisions/0004-v2-foundation.md) for the Foundation and [ADR 0005](decisions/0005-config-auth.md) for configuration and credentials.

## Components

- `cmd` exposes Cobra commands, performs interactive setup and renders diagnostics. Help, version and completion do not initialize any secret service.
- `internal/bws` is the sole Bitwarden I/O boundary. It invokes the official BWS executable using `exec.CommandContext`, forces JSON and disables color. Project discovery decodes project names and full UUIDs, accepts empty results and rejects malformed records or duplicate UUIDs.
- `internal/config` parses strict schemas, handles serialized metadata writes and resolves trusted configuration into typed context without a token.
- `internal/credential` is the native token-storage boundary and maps keychain errors to safe messages.
- `internal/environment` validates and maps `<app>__<KEY>`. Application names match `^[a-z0-9][a-z0-9-]*$`. Environment keys match `^[A-Za-z_][A-Za-z0-9_]*$`. The first double underscore separates the namespace from the key. `shared` is reserved for explicit shared operations. The reusable merge logic detects duplicate keys within a selected namespace and gives app values precedence over shared values.
- `internal/process` resolves child executables, overlays selected environment entries, and handles process status and signals.
- `internal/dotenv` owns literal parsing, sorted rendering, comparison and guarded plaintext file installation.
- `internal/output` contains reusable output formatting and dotenv rendering. Command-level selection and disclosure policy belong to the future caller.

## Dependencies

The Go module is `bwsenv` and declares Go 1.25.0. Cobra v1.10.2 (Apache-2.0, Go 1.15 minimum) remains the command framework. Its linked dependencies are pflag (BSD-3-Clause) and the Windows-specific mousetrap (Apache-2.0). The existing internal renderers use godotenv (MIT) and YAML v3 (MIT and Apache-2.0 terms). Their Go requirements fit the declared module minimum. The application remains MIT-licensed. Distribution must retain applicable dependency notices before publishing.

BWS runs as a separately installed executable. There is no linked Bitwarden SDK. Alpha.2 uses go-toml (MIT) for parsing, go-keyring (MIT) for Windows and Linux storage, flock (BSD-3-Clause) for metadata serialization and x/term (BSD-3-Clause) for masked terminal input. The Linux D-Bus and Windows Credential Manager backends use godbus/dbus (BSD-2-Clause) and wincred (MIT). These versions retain compatibility with the declared Go minimum. [Cobra module metadata](https://github.com/spf13/cobra/blob/v1.10.2/go.mod) · [BWS source and licensing](https://github.com/bitwarden/sdk-sm/tree/bws-v2.1.0)

## Physical projects

Bitwarden's Free plan currently includes three physical projects, three machine accounts, two users and unlimited secret storage. A physical project can contain several bwsenv application namespaces. A machine account can access multiple projects when Bitwarden grants it access. bwsenv does not enforce provider plan limits. [Secrets Manager plans](https://bitwarden.com/help/secrets-manager-plans/) · [Machine accounts](https://bitwarden.com/help/machine-accounts/)
