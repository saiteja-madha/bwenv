<div align="center">
  <img src="docs/assets/logo.svg" width="104" alt="bwsenv logo">
  <h1>bwsenv</h1>
  <p><strong>One Bitwarden project. Many applications.</strong></p>
</div>

bwsenv is an independent open-source CLI for organizing application-scoped environment variables in [Bitwarden Secrets Manager](https://bitwarden.com/help/secrets-manager-cli/). Keys such as `immich__DB_PASSWORD` and `shared__TZ` can coexist in one physical project.

Run setup using the [configuration guide](docs/configuration.md), then manage or inject application variables using the [secrets and runtime guide](docs/secrets-and-run.md). The [roadmap](docs/roadmap.md) tracks upcoming milestones.

## Quick start

After installing [official BWS](https://bitwarden.com/help/secrets-manager-cli/) and building or installing bwsenv, run:

    bwsenv setup
    cd my-app
    bwsenv init
    bwsenv push --dry-run
    bwsenv push
    bwsenv run -- npm run dev

Use `push` when you have an existing dotenv file to import. See [examples](docs/examples.md) for CI and Docker Compose.

## Build from source

    git clone https://github.com/saiteja-madha/bwenv.git bwsenv
    cd bwsenv
    make build
    ./bwsenv version
    ./bwsenv --help

See the [release guide](docs/releasing.md) for installation and checksum verification. Published v1 artifacts belong to the previous product name and CLI.

See the [documentation index](docs/README.md), [security model](docs/security.md) and [contribution guide](CONTRIBUTING.md). bwsenv is unaffiliated with Bitwarden.
