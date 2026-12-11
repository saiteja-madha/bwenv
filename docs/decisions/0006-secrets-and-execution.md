# ADR 0006 · Secret visibility and process execution

Accepted for alpha.3.

- Reuse the official project-scoped BWS list operation. BWS 2.1 retrieves full secret records, including values. Validate project IDs and unique secret IDs before using a response. Map normal listings to metadata-only records before rendering. Duplicate managed keys fail before reads, writes or execution proceed.
- Reserve `--shared` for explicit shared operations. Ordinary writes address an application's exact key. Upserts list the project and create or edit by the resolved identity. The upstream CLI does not offer a conditional write by key, so concurrent writers can race. Inspect ambiguous failures before retrying.
- Use direct execution by default, with explicit shell invocation for shell expressions. Resolve the executable before fetching secrets. Unix children stay in the foreground process group for terminal access and receive forwarded parent signals. Windows uses native console interrupt semantics. Native Windows execution remains to be verified on a Windows runner.
- Apply selection to injected values. Preserve inherited variables by default and use `--clean` to omit them except for Windows `SYSTEMROOT`. Filter machine authentication from both sources.
- Keep dotenv synchronization and configured required-variable checks in their roadmap milestones.

[Official BWS secret operation source](https://github.com/bitwarden/sdk-sm/blob/bws-v2.1.0/crates/bws/src/command/secret.rs)
