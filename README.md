<div align="center">
  <p><img src="docs/assets/bwsenv-logo.png" width="96" alt="bwsenv logo"></p>
  <h1>bwsenv</h1>
  <p><strong>One Bitwarden project. Many applications.</strong></p>
  <p>Run each app with its own environment variables from Bitwarden Secrets Manager.</p>
  <p>
    <a href="#quick-start">Quick start</a> ·
    <a href="docs/releasing.md#installation-from-a-published-release">Install</a> ·
    <a href="docs/reference/cli.md">CLI reference</a> ·
    <a href="docs/README.md">Documentation</a>
  </p>
</div>

## Quick start

Install [bwsenv](docs/releasing.md#installation-from-a-published-release) and the [official Bitwarden Secrets Manager CLI](https://bitwarden.com/help/secrets-manager-cli/). In Bitwarden, give a machine account access to your project and create an access token for it. [Setup guide](docs/configuration.md#interactive-setup)

```sh
bwsenv setup                # Connect your Bitwarden project, for example as dev
cd my-app
bwsenv init                 # Configure this directory for your app
bwsenv list                 # Check which keys are available
bwsenv run -- npm run dev   # Start your app with those variables
```

If your variables already live in a local `.env` file, preview the import with `bwsenv push --dry-run`, then apply it with `bwsenv push`. Run `bwsenv init` in each application directory. Run `bwsenv setup` again when you want to connect another Bitwarden project. [Dotenv guide](docs/dotenv.md)

## How it works

Give each app its own prefix in the same Bitwarden project. When you run an app, bwsenv selects its keys, strips the prefix, and passes the variables to the child process. Shared keys are opt-in. [Secrets and runtime guide](docs/secrets-and-run.md)

| Key in Bitwarden | Variable in your app | Scope |
| --- | --- | --- |
| `api__DATABASE_URL` | `DATABASE_URL` | `api` |
| `worker__QUEUE_URL` | `QUEUE_URL` | `worker` |
| `shared__TZ` | `TZ` | Apps that opt in to shared keys |

- **Manage keys.** List names without printing values, or set and remove individual secrets.
- **Sync dotenv files.** Preview changes with `diff` or `push --dry-run`, then update Bitwarden or pull values to a file.
- **Validate and run.** Check required variables before starting a command and inject them without writing a plaintext `.env` file. [Validation guide](docs/validation.md)

## Build from source

```sh
git clone https://github.com/saiteja-madha/bwsenv.git bwsenv
cd bwsenv
make build
./bwsenv --help
```

See the [examples](docs/examples.md) for CI and Docker Compose, the [security model](docs/security.md) for access and secret handling, and the [roadmap](docs/roadmap.md) for planned work. Contributions are covered in the [contribution guide](CONTRIBUTING.md).

bwsenv is an independent open-source project and is unaffiliated with Bitwarden.
