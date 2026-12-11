# Implementation roadmap

This roadmap records the Foundation milestone and tracks subsequent work.

## Repository audit

- Reuse the Cobra entry point, namespace resolution and merge logic, renderers, and BWS subprocess fixtures.
- The v1 commands expose obsolete positional syntax and flags. The default listing can reveal values. Shell execution and dotenv import have semantics that differ from the v2 design.
- The BWS adapter forwards upstream stderr on success and failure, has no deadline, and can inherit unrelated BWS configuration and routing.
- The installer verifies SHA-256. The Homebrew formula pins v1 artifacts, so it cannot be used to distribute the renamed binary. CI already covers three operating systems and five release build targets.

## v2.0.0-alpha.1 · Foundation

- [x] Rename the binary, module, docs and delivery tooling while retaining the existing remote address.
- [x] Remove the v1 public commands and flags while retaining reusable internal code.
- [x] Enforce strict namespace syntax and reserve shared for explicit storage operations.
- [x] Discover physical projects through the BWS adapter.
- [x] Bound subprocesses, suppress unsafe diagnostics and isolate BWS state and routing.
- [x] Record architecture, security and migration decisions.
- [x] Verify offline tests, upstream BWS compatibility, builds, distribution fixtures, lint and security checks.

### Foundation verification

- Linux unit and race tests, Go 1.24.3 minimum-version tests, vet, golangci-lint, ShellCheck, actionlint, module integrity, and documentation links passed.
- All five release binaries and the non-native test packages cross-compiled. Linux CLI smoke tests verified version metadata, completion generation and rejection of obsolete arguments.
- The official BWS 2.1.0 help contract, fake subprocess tests, installer checksum fixture and Homebrew formula fixtures passed. Native Homebrew installation and hosted CodeQL were unavailable in the local Linux environment.
- Govulncheck on Go 1.26.12 found no vulnerabilities. The scanner could not load Go 1.27.5 standard-library sources. Live Bitwarden verification remains a later milestone and requires authorized isolated resources.

## v2.0.0-alpha.2 · Configuration and authentication

- [x] Load and validate strict, versioned global and local TOML. Serialize global writes and protect local config from overwrite.
- [x] Resolve CLI, environment, trusted local and global settings into a coherent project and region context.
- [x] Resolve and manage native credential references with optional external tokens for headless use.
- [x] Implement interactive setup and init, local project mappings, trust approval, status and doctor.
- [x] Cover trust, strict schema failures, redaction, keychain errors, headless use and project access with offline tests.
- [x] Complete verification and document any limitations.

### Configuration and authentication verification

- Unit and race tests, Go 1.25.0 tests, vet, golangci-lint, ShellCheck, actionlint, module integrity, documentation links and distribution fixtures passed.
- The BWS 2.1.0 help contract and all five release builds passed. Non-native test packages cross-compiled. A Linux pseudo-terminal smoke test exercised setup, masked token entry, init and doctor using a fake BWS executable.
- Govulncheck on Go 1.26.12 reported no vulnerabilities for the Linux, Windows and macOS targets checked.
- Live Bitwarden, native keychain round trips, native Homebrew installation and hosted CodeQL were outside local verification. See [ADR 0005](decisions/0005-config-auth.md) for platform and routing decisions.

## v2.0.0-alpha.3 · Secrets and execution

- [x] Discover application namespaces and list secret metadata without values.
- [x] Reveal values explicitly and implement scoped set and confirmed unset.
- [x] Support opt-in shared values and explicit shared mutations.
- [x] Execute directly, preserve streams and status, and allow explicit shell use.
- [x] Filter injected keys and active credentials, support clean environments, and reject Windows key collisions.
- [x] Finish verification and record limitations.

### Secrets and execution verification

- Unit and race tests, Go 1.25.0 tests, vet, linters, module integrity, documentation links and distribution fixtures passed.
- The BWS 2.1.0 help contract and all five release builds passed. Non-native test packages cross-compiled. Linux tests exercised subprocess streams, direct arguments, shell execution and Unix signal handling.
- A built CLI smoke test with fake BWS verified metadata output, exact stdin writes, machine-token isolation and child exit status. Govulncheck reported no vulnerabilities for the Linux, Windows and macOS targets checked.
- Live Bitwarden, native Windows and macOS runtime behavior, Homebrew installation and hosted CodeQL were outside local verification.

## v2.0.0-beta.1 · Dotenv lifecycle

- [x] Resolve dotenv inputs and implement literal, round-trip parsing.
- [x] Implement push, pull, diff and export with app-owned synchronization.
- [x] Cover dry runs, explicit pruning, partial failures and value-free comparisons.
- [x] Protect plaintext destinations and require overwrite authorization.
- [x] Verify and record milestone results.

Linux unit and race tests, lint, BWS 2.1.0 help compatibility, all five builds, Windows test cross-compilation and the Linux vulnerability scan passed. Native filesystem behavior on macOS and Windows remains for platform verification.

## v2.0.0 · Release preparation

- [x] Validate required and non-empty values before execution when rules are configured.
- [x] Support example-based rules, selective validation and names-only template output.
- [x] Add security regressions for symlinked inputs, overwrite behavior and value redaction.
- [x] Build all five release targets, generate and verify their checksums, and generate the stable Homebrew formula and distribution notices.
- [x] Verify installer, command and distribution fixtures and document local development, CI and Compose examples.
- [x] Complete live Bitwarden acceptance on Linux, macOS and Windows against authorized disposable projects. See the [live validation report](live-validation.md).
- [x] Publish v2.0.0, verify the checksums of all five hosted binaries and smoke-test the hosted Linux installer.

### Release preparation verification

- Linux unit and race tests, Go 1.25.0 tests, vet, linters, module verification, documentation links, and the BWS 2.1.0 help contract passed.
- A built CLI with fake BWS passed an offline workflow covering diff, dry run, push, pull, export, templates, required-key validation and execution. Windows and macOS binaries and tests cross-compiled. Govulncheck on Go 1.26.12 reported no vulnerabilities for the Linux, Windows and macOS targets checked.
- The five hosted binary checksums verified, the generated Homebrew formula passed Ruby syntax validation, and hosted CodeQL passed on the release commit. The live matrix exercised the CLI natively on Windows and macOS. Native keychain round trips, EU cloud behavior and native Homebrew installation remain unverified.

## Setup and CLI help improvements

- [x] Simplify first-time setup and reuse saved or external access tokens to connect additional projects.
- [x] Support external-token project mappings with their own region and no access token label.
- [x] Add confirmed replacement of saved access tokens with linked-project discovery checks.
- [x] Group top-level help by configuration, application environments, and CLI utilities.
- [x] Reject selected startup control keys in `run` and strip inherited loader controls from BWS subprocesses. Document the upstream write argument exposure.

## Subsequent milestones

- [ ] v2.1.0 · Advanced application operations and SDK evaluation.
- [ ] v2.2.0 · Terminal UI.
