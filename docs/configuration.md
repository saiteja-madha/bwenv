# Configuration and authentication

## Interactive setup

Install official BWS 2.1 or later in the 2.x series on a trusted absolute PATH entry. In Bitwarden, create or select a machine account, assign it access to the projects it needs and issue an access token. [Official BWS CLI](https://bitwarden.com/help/secrets-manager-cli/) · [Machine accounts](https://bitwarden.com/help/machine-accounts/) · [Access tokens](https://bitwarden.com/help/access-tokens/)

    bwsenv setup
    cd my-app
    bwsenv init
    bwsenv status
    bwsenv doctor

Setup prompts for the cloud region and reads the token from the terminal with echo disabled. Select one or more accessible projects and give each an alias. The first selection becomes the default if none exists. The setup prompt lets you save the token in the OS keychain or supply it externally on subsequent calls. Init suggests an app namespace from the directory name, defaults shared inclusion to off and can associate a dotenv filename without opening it. Init creates and trusts its configuration and refuses to overwrite an existing file.

## Global metadata

The file is `bwsenv/config.toml` within the OS user configuration directory. Linux uses `$XDG_CONFIG_HOME` or `~/.config`, macOS uses `~/Library/Application Support`, and Windows uses `%APPDATA%`. New files use owner-only permissions where supported. The configuration stores full project UUIDs and credential references.

```toml
version = 1
default_project = "dev"

[credentials.machine]
region = "us"

[projects.dev]
id = "e325ea69-a3ab-4dff-836f-b02e013fe530"
credential = "machine"
```

Project and credential aliases use 1 to 63 lowercase ASCII letters, digits or hyphens and start with a letter or digit. Projects can share a credential alias. Use `bwsenv project list` to inspect mappings and `bwsenv project remove ALIAS` to remove one locally. Removing the default mapping clears the default. `bwsenv auth list` shows credential references. `bwsenv auth remove ALIAS` removes the saved token while keeping its regional reference and project mappings. Revocation is a separate action in Bitwarden.

## Local metadata

Place `.bwsenv.toml` in the current application directory.

```toml
version = 1
project = "dev"
app = "my-app"
include_shared = false

[dotenv]
file = ".env.local"

[validation]
required = ["DATABASE_URL"]
non_empty = ["DATABASE_URL"]
```

The optional dotenv table records a relative path only. The optional validation table records required and non-empty names for [validation](validation.md). Both schemas reject unknown fields, duplicates and invalid values. Machine tokens belong in the native keychain or the environment.

Review a repository's configuration before running `bwsenv trust` from its directory. Trust binds the canonical directory to the exact file contents. A moved or edited file requires new approval. `--no-local` ignores repository configuration and is appropriate for CI and other explicit invocations.

## Resolution and headless use

Project and app selection, region and shared settings use CLI overrides, then environment variables, then trusted local settings, then global defaults. Choose `--project ALIAS` or `--project-id UUID`. Their environment equivalents are `BWSENV_PROJECT` and `BWS_PROJECT_ID`. A mapped project's region must agree with any explicit region. Direct UUID selection uses a token supplied externally and the US region unless another region is selected.

Inject `BWS_ACCESS_TOKEN` through the CI platform's secret mechanism and supply the full `BWS_PROJECT_ID` through its environment. Set `BWSENV_REGION=eu` for the EU cloud.

    bwsenv status --no-local --app my-app --json
    bwsenv doctor --no-local --app my-app

`BWS_ACCESS_TOKEN` takes precedence over keychain retrieval. A configured alias supplies a fallback keychain reference if the token is unset. `status` shows configuration and the expected token source without connecting to Bitwarden or opening the keychain. `doctor` checks the executable, validates configuration, and uses read-only project discovery to check authentication and project access. When the keychain is locked or unavailable, unlock or start the platform service or supply the token externally.

The CLI supports US and EU Bitwarden cloud routing in this milestone. See the [security model](security.md) for credential and trust boundaries.
