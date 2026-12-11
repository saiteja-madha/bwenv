# bwsenv documentation

- [Implementation roadmap](roadmap.md) records audit findings and milestone acceptance criteria.
- [Secrets and runtime execution](secrets-and-run.md) covers scoped operations and child environments.
- [ADR 0006](decisions/0006-secrets-and-execution.md) records secret visibility and execution decisions.
- [Dotenv lifecycle](dotenv.md) covers push, pull, diff, and export.
- [ADR 0007](decisions/0007-dotenv.md) records dotenv and file handling decisions.
- [Validation and templates](validation.md) covers required keys and names-only output.
- [Examples](examples.md) covers local development, CI and Docker Compose.
- [ADR 0008](decisions/0008-validation-and-release.md) records validation and release decisions.
- [CLI reference](reference/cli.md) covers command groups, setup, token rotation, and environment operations.
- [Configuration and authentication](configuration.md) covers first-time setup, connecting more projects, access token rotation, trust, and automation.
- [Architecture](architecture.md) describes the implementation and dependencies.
- [ADR 0004](decisions/0004-v2-foundation.md) records the Foundation design decisions.
- [ADR 0005](decisions/0005-config-auth.md) records configuration, credential and trust decisions.
- [Security](security.md) describes the BWS trust boundary, process argument exposure, runtime startup controls, and storage migration.
- [Reporting a vulnerability](../SECURITY.md) explains how to report security issues privately.
- [Live release validation](live-validation.md) records the verified candidate, platform results and release limitations.
- [Testing](testing.md) covers offline verification and upstream compatibility.
- [Releasing](releasing.md) documents release readiness, publishing and hosted installation.
- [Contributing](../CONTRIBUTING.md) explains the development workflow.

Historical decisions superseded by Foundation are [ADR 0002](decisions/0002-bws-aligned-cli.md) and [ADR 0003](decisions/0003-app-discovery.md).
