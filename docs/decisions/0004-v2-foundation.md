# ADR 0004 · bwsenv v2 foundation

Accepted for alpha.1. Supersedes the v1 CLI and discovery decisions.

- Keep Cobra and the official BWS executable. Keep discovery inside the adapter for alpha.2 setup. The future public project commands manage local mappings.
- Retire the v1 CLI surface. Reuse tested internal namespace, response and rendering code in the later milestones.
- Use the first double underscore to split stored keys. App names cannot contain underscores, so keys may still start with an underscore or contain consecutive underscores. Treat shared as a reserved storage namespace.
- Supply a private, temporary BWS profile containing fixed cloud routing and state opt-out. Pass credentials in the BWS subprocess environment. Keep application configuration and credential storage for alpha.2.
- Report fixed operation names and failure classes. Suppress upstream stderr and avoid logging subprocess arguments.

The BWS subprocess also strips inherited loader controls as defense in depth. The documented CLI still takes secret write values in process arguments. See the [security model](../security.md).
