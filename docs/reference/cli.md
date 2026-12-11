# CLI reference

| Command | Behavior |
|---|---|
| `bwsenv --help` | Show commands and flags |
| `bwsenv version` | Print version, commit and build timestamp |
| `bwsenv --version` | Print the short version |
| `bwsenv completion SHELL` | Generate completions for Bash, Zsh, Fish or PowerShell |
| `bwsenv setup` | Connect Bitwarden projects using a saved, external, or newly entered access token |
| `bwsenv init` | Create and trust a local application configuration |
| `bwsenv trust` | Approve the current local configuration after reviewing it |
| `bwsenv auth add ALIAS [--region us\|eu]` | Verify a machine token and save it in the OS keychain |
| `bwsenv auth list [--json]` | List credential aliases and regions |
| `bwsenv auth replace LABEL` | Verify that a replacement can discover linked projects and save it under the same label after confirmation |
| `bwsenv auth remove ALIAS` | Remove the local keychain token |
| `bwsenv auth status` | Verify the selected machine credential by listing accessible projects |
| `bwsenv project list [--json]` | List local project mappings |
| `bwsenv project add ALIAS --id UUID --credential ALIAS [--default]` | Add a local mapping |
| `bwsenv project remove ALIAS` | Remove a local mapping |
| `bwsenv status [--json]` | Show effective configuration and its sources |
| `bwsenv app list [--json]` | List application namespaces and key counts across the selected Bitwarden project |
| `bwsenv list [--json] [--shared]` | List key names and sources |
| `bwsenv get KEY [--json] [--shared]` | Explicitly reveal one value |
| `bwsenv set KEY [--stdin] [--shared]` | Create or update one value |
| `bwsenv unset KEY [--yes] [--shared]` | Delete one key after authorization |
| `bwsenv run -- COMMAND [ARG...]` | Execute with the selected application environment |
| `bwsenv push [--file FILE] [--dry-run] [--prune]` | Apply an app-owned dotenv plan |
| `bwsenv pull [--file FILE] [--overwrite]` | Write app-owned values to an authorized dotenv file |
| `bwsenv diff [--file FILE] [--json]` | Compare local and remote app-owned variables |
| `bwsenv export [--include-shared]` | Explicitly reveal dotenv output on stdout |
| `bwsenv validate [--requirements FILE]` | Check required and non-empty keys |
| `bwsenv template [--file FILE]` | Generate a names-only dotenv example |
| `bwsenv doctor` | Diagnose dependency, configuration, authentication and project access failures |

Help, version and completion require only the bwsenv executable. Top-level help groups commands under Setup and configuration, Application environments, and CLI utilities. Setup, init, auth add, and auth replace are interactive. Setup, auth add, auth replace, auth status, and doctor can make read-only BWS requests. Project commands only change local mappings. A failure returns a nonzero exit status.

Status, doctor, auth status, and the secret and runtime commands accept configuration selection overrides.

| Flag | Environment equivalent |
|---|---|
| `--project ALIAS` | `BWSENV_PROJECT` |
| `--project-id UUID` | `BWS_PROJECT_ID` |
| `--app NAME` | `BWSENV_APP` |
| `--region REGION` | `BWSENV_REGION` |
| `--include-shared=true` or `--include-shared=false` | `BWSENV_INCLUDE_SHARED` with `true` or `false` |
| `--no-local` | Ignore the current directory's configuration |

See the [configuration guide](../configuration.md) for setup, trust, and credential precedence. See [secrets and execution](../secrets-and-run.md) for shared targeting, input and runtime filters.

See the [dotenv lifecycle guide](../dotenv.md) for parsing, pruning and overwrite behavior.

See the [validation guide](../validation.md) for run-time requirements and selective validation.
