# Foundation CLI reference

| Command | Behavior |
|---|---|
| `bwsenv --help` | Show available commands and flags |
| `bwsenv version` | Print version, commit and build timestamp |
| `bwsenv --version` | Print the short version |
| `bwsenv completion SHELL` | Generate completions for Bash, Zsh, Fish or PowerShell |

Each utility works without BWS or credentials and returns a nonzero exit status on failure.

Foundation discovers accessible physical projects through an internal BWS method. Setup will use that method in alpha.2. The public `project` commands specified for v2 will manage local project mappings.
