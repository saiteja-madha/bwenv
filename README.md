<div align="center">
  <img src="docs/assets/logo.svg" width="104" alt="bwsenv logo">
  <h1>bwsenv</h1>
  <p><strong>One Bitwarden project. Many applications.</strong></p>
</div>

bwsenv is an independent open-source CLI for organizing application-scoped environment variables in [Bitwarden Secrets Manager](https://bitwarden.com/help/secrets-manager-cli/). Keys such as `immich__DB_PASSWORD` and `shared__TZ` can coexist in one physical project.

The current milestone supports project discovery, local configuration and native credential storage. See the [configuration guide](docs/configuration.md) to run setup and check access. Secret management and runtime injection remain on the [roadmap](docs/roadmap.md).

## Build from source

    git clone https://github.com/saiteja-madha/bwenv.git bwsenv
    cd bwsenv
    make build
    ./bwsenv version
    ./bwsenv --help

Build from the checkout containing the current milestone. Published v1 artifacts belong to the previous product name and CLI.

See the [documentation index](docs/README.md), [security model](docs/security.md) and [contribution guide](CONTRIBUTING.md). bwsenv is unaffiliated with Bitwarden.
