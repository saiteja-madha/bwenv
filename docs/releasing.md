# Releasing

Build the configuration and authentication milestone locally with `make build VERSION=v2.0.0-alpha.2`. Build all five release targets with `make build-all VERSION=v2.0.0-alpha.2`. Both commands build locally.

The release workflow listens for `v*` tags. It builds binaries named `bwsenv-<os>-<arch>`, adds checksums and provenance, and publishes them when invoked by an authorized tag push. Repository links retain the current GitHub slug.

The macOS/Linux installer requires a matching SHA-256 entry before installation. Use `BWSENV_VERSION` to select an available bwsenv tag. Existing v1 releases contain differently named assets. The checked-in Homebrew formula builds from source with `--HEAD`. The release workflow can generate a binary formula using published checksums after a stable v2 release. Milestone verification uses synthetic checksums and installer fixtures.
