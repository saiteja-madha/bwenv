# Security

The Bitwarden machine account determines which projects and secrets it can access. Application namespaces organize keys within the selected project. Grant each machine account the project permissions it needs. Bitwarden administers machine-account permissions and token issuance. [Machine accounts](https://bitwarden.com/help/machine-accounts/) · [Access tokens](https://bitwarden.com/help/access-tokens/)

## Foundation subprocess boundary

Install the official BWS executable on a trusted absolute PATH entry. The adapter rejects relative executable paths. The operating system and executable remain trusted. BWS receives the inherited environment with BWS configuration overrides and common execution-loader controls removed.

A private temporary profile contains only the approved US or EU API and identity endpoints and sets `state_opt_out = "true"`. The adapter removes inherited `BWS_*` entries regardless of case and common loader controls (`LD_*`, `DYLD_*`, `NODE_OPTIONS`, `BASH_ENV` and `ENV`), then supplies only the selected machine token as `BWS_ACCESS_TOKEN`. An explicit adapter token takes precedence over the host's token. It leaves existing BWS profiles and authentication state untouched. BWS v2.1.0 implements state opt-out through the selected profile. [Official BWS CLI reference](https://bitwarden.com/help/secrets-manager-cli/) · [BWS v2.1.0 authentication path](https://github.com/bitwarden/sdk-sm/blob/bws-v2.1.0/crates/bws/src/main.rs)

BWS gets a 30-second deadline or the caller's shorter deadline. Standard error is discarded on success and failure. Errors report fixed operation names and failure classes, with a process status when available. Diagnostics exclude subprocess arguments and response bodies. The adapter does not retry failed operations or persist tokens or decrypted secrets. A temporary profile left by abrupt process termination contains routing metadata only.

**Process argument exposure.** Official BWS create and edit operations require values in process arguments; the documented CLI provides no stdin or file input for those values. Local process inspection can reveal them even when bwsenv reads input through masked input or stdin. This remains an upstream limitation tracked in [Bitwarden issue #1568](https://github.com/bitwarden/sdk-sm/issues/1568). See [secrets and runtime execution](secrets-and-run.md) for command behavior and environment filtering.

**Runtime startup variables.** Stored keys named `LD_*`, `DYLD_*`, `NODE_OPTIONS`, `BASH_ENV` or `ENV` are rejected when selected for injection by `run` because they can alter executable startup or load code. Use `--exclude` to skip an existing key and `--clean` to drop inherited variables. Runtime values can still influence the program launched by `run`; use trusted secrets and launch commands.

## Configuration and keychains

Global configuration stores project UUIDs, credential aliases and fixed Bitwarden cloud regions. Repository configuration can select an existing project alias only after its path and exact contents have been trusted. The parser rejects credential, token and server URL fields in local configuration. Use `--no-local` for explicit automation. A checksum records which bytes the user approved. Global configuration and the local execution environment remain under the user's control.

Interactive input disables terminal echo. Tokens are passed to BWS in its subprocess environment and are never written by bwsenv as plaintext files. Opt-in storage uses the platform's credential service. macOS uses a bounded invocation of the system `security` executable, with keychain writes sent through stdin. Windows uses Credential Manager. Linux uses Secret Service over an existing session bus identified by `DBUS_SESSION_BUS_ADDRESS`. bwsenv does not launch a bus. If it is unavailable, supply the token externally. Removing a local token leaves the Bitwarden token active until it is revoked there.

The supported routing choices are the US and EU Bitwarden cloud endpoints. A selected mapping and an explicit region must agree. Neither repository metadata nor inherited BWS routing variables can introduce an arbitrary endpoint.

## Legacy namespace migration

Foundation leaves stored secrets unchanged. Valid app and shared keys retain their format. Incompatible v1 application names include uppercase letters, periods and underscores.

Before any future migration, inventory key metadata by project and record the full UUID of each candidate secret. Review prefixes ending in an underscore against the original app inventory. For example, `foo___TOKEN` could mean either v1 `foo_` plus `TOKEN` or `foo` plus `_TOKEN`. Resolve such cases with the owner before planning changes.

Choose each target namespace explicitly. Compare proposed full keys with all existing keys, including shared and unmanaged records, and reject duplicate targets. Run a read-only preview listing old key, proposed key and secret ID, without values or notes. Obtain explicit approval, then use an authorized in-place key edit by ID and verify the resulting keys. Preserve IDs and values. Foundation provides the migration procedure.
