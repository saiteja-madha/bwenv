# Required variables and templates

Declare required names in a trusted local configuration.

```toml
[validation]
required = ["DATABASE_URL", "PORT"]
non_empty = ["DATABASE_URL"]
```

A required variable must exist. A non-empty variable must exist with a value other than the empty string. Validation reports names only.

    bwsenv validate
    bwsenv validate --requirements .env.example
    bwsenv template --file .env.example

Validate checks the effective remote environment, including shared variables when enabled. With no configured rules, it uses an existing `.env.example` in the current directory unless `--no-local` is set. Example assignments declare required names. Their values carry no validation rules. An explicit `--requirements FILE` adds names to any configured rules.

Run automatically checks configured rules against the actual child environment after merging, filtering and removing machine authentication. Inherited variables can satisfy a rule unless `--clean` is selected. Run reads a dotenv example only when explicitly passed via `--requirements FILE`. Passing `-` consumes stdin as the requirements input.

By default, filtering keeps all requirements in force. To validate only the intended subset, explicitly add `--validate-selected` alongside `--only` or `--exclude`.

    bwsenv run --only DATABASE_URL --validate-selected -- npm run migrate

Template includes the selected remote key names and configured validation names, each with an empty value. It prints to stdout unless a file is selected. File creation refuses to overwrite an existing destination.
