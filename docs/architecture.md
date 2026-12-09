# Architecture

[ADR 0004](decisions/0004-v2-foundation.md) records Foundation's implementation choices.

## Components

- `cmd` exposes the Cobra utility commands and maps CLI failures to a nonzero exit status. Utilities do not initialize any secret service.
- `internal/bws` is the sole Bitwarden I/O boundary. It invokes the official BWS executable using `exec.CommandContext`, forces JSON and disables color. Project discovery decodes project names and full UUIDs, accepts empty results and rejects malformed records or duplicate UUIDs.
- `internal/environment` validates and maps `<app>__<KEY>`. Application names match `^[a-z0-9][a-z0-9-]*$`. Environment keys match `^[A-Za-z_][A-Za-z0-9_]*$`. The first double underscore separates the namespace from the key. `shared` is reserved for explicit shared operations. The reusable merge logic detects duplicate keys within a selected namespace and gives app values precedence over shared values.
- `internal/output` contains reusable output formatting and dotenv rendering. Command-level selection and disclosure policy belong to the future caller.

## Dependencies

The Go module is `bwsenv` and declares Go 1.24.3. Cobra v1.10.2 (Apache-2.0, Go 1.15 minimum) remains the command framework. Its linked dependencies are pflag (BSD-3-Clause) and the Windows-specific mousetrap (Apache-2.0). The existing internal renderers use godotenv (MIT) and YAML v3 (MIT and Apache-2.0 terms). Their Go requirements fit the declared module minimum. The application remains MIT-licensed. Distribution must retain applicable dependency notices before publishing.

BWS runs as a separately installed executable. Foundation adds no SDK, native keychain dependency or application configuration parser. [Cobra module metadata](https://github.com/spf13/cobra/blob/v1.10.2/go.mod) · [BWS source and licensing](https://github.com/bitwarden/sdk-sm/tree/bws-v2.1.0)

## Physical projects

Bitwarden's Free plan currently includes three physical projects, three machine accounts, two users and unlimited secret storage. A physical project can contain several bwsenv application namespaces. A machine account can access multiple projects when Bitwarden grants it access. bwsenv does not enforce provider plan limits. [Secrets Manager plans](https://bitwarden.com/help/secrets-manager-plans/) · [Machine accounts](https://bitwarden.com/help/machine-accounts/)
