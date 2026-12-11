# Examples

## Local development

Run interactive [setup](configuration.md) once. Choose a project alias and a credential with access to that project.

    cd my-app
    bwsenv init
    bwsenv diff --file .env
    bwsenv push --file .env --dry-run
    bwsenv push --file .env
    bwsenv run -- npm run dev

Review the preview before pushing. Use `bwsenv template` to print the variable names as a starting point for a checked-in example.

## CI

Inject `BWS_ACCESS_TOKEN` from the CI secret store and set `BWS_PROJECT_ID` to the project's UUID. Set `BWSENV_REGION=eu` for EU. Use a machine account with read access to the project.

    bwsenv doctor --no-local --app my-app
    bwsenv run --no-local --app my-app --requirements .env.example -- npm test

The child receives injected app values. Runner variables also remain available unless you select `--clean`.

## Homelab and Docker Compose

A single physical project can hold variables for several services. For example, store `photos__DOMAIN` and `wiki__DOMAIN` in the same project. An opt-in shared key such as `shared__TZ` can supply defaults.

    bwsenv run --project homelab --app photos --include-shared -- docker compose up -d

Compose receives the variables for interpolation. Use Compose's `environment` settings to pass specific variables to containers. A container that receives an environment variable may expose it through Docker inspection to authorized users. Keep the Bitwarden machine account scoped to the projects it needs.
