# CLI reference

| Command | Behavior |
|---|---|
| `bwsenv --help` | Show commands and flags |
| `bwsenv version` | Print version, commit and build timestamp |
| `bwsenv --version` | Print the short version |
| `bwsenv completion SHELL` | Generate completions for Bash, Zsh, Fish or PowerShell |
| `bwsenv setup` | Discover accessible physical projects and save local mappings |
| `bwsenv init` | Create and trust a local application configuration |
| `bwsenv trust` | Approve the current local configuration after reviewing it |
| `bwsenv auth add ALIAS [--region us\|eu]` | Verify a machine token and save it in the OS keychain |
| `bwsenv auth list [--json]` | List credential aliases and regions |
| `bwsenv auth remove ALIAS` | Remove the local keychain token |
| `bwsenv auth status` | Verify the selected machine credential by listing accessible projects |
| `bwsenv project list [--json]` | List local project mappings |
| `bwsenv project add ALIAS --id UUID --credential ALIAS [--default]` | Add a local mapping |
| `bwsenv project remove ALIAS` | Remove a local mapping |
| `bwsenv status [--json]` | Show effective configuration and its sources |
| `bwsenv doctor` | Diagnose dependency, configuration, authentication and project access failures |

Help, version and completion require only the bwsenv executable. Setup, init and auth add are interactive. Setup, auth add, auth status and doctor can make read-only BWS requests. Project commands only change local mappings. A failure returns a nonzero exit status.

Status, doctor and auth status support these selection overrides.

| Flag | Environment equivalent |
|---|---|
| `--project ALIAS` | `BWSENV_PROJECT` |
| `--project-id UUID` | `BWS_PROJECT_ID` |
| `--app NAME` | `BWSENV_APP` |
| `--region REGION` | `BWSENV_REGION` |
| `--include-shared=true` or `--include-shared=false` | `BWSENV_INCLUDE_SHARED` with `true` or `false` |
| `--no-local` | Ignore the current directory's configuration |

See the [configuration guide](../configuration.md) for setup, trust, and credential precedence. Secret management and runtime injection are subsequent milestones.
