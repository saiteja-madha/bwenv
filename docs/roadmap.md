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

## Subsequent milestones

- [ ] alpha.2 · Configuration, credentials, setup, init, status and doctor.
- [ ] alpha.3 · Application and secret commands, shared settings and runtime injection.
- [ ] beta.1 · Dotenv synchronization and safe file handling.
- [ ] v2.0.0 · Validation, templates, authorized live verification and public distribution.
- [ ] v2.1.0 · Advanced application operations and SDK evaluation.
- [ ] v2.2.0 · Terminal UI.
