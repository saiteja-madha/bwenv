# ADR 0005 · Configuration and credential resolution

Accepted for alpha.2.

- Store versioned TOML metadata in the OS configuration directory and use a strict decoder. Serialize application-managed global writes with an OS file lock and replace the file from a private temporary file in the same directory. Install the local config with a create-only hard link so a concurrent init cannot overwrite it.
- Treat repository files as untrusted until explicitly approved with `bwsenv trust`. Init records consent for the exact bytes it creates. Store the location and content fingerprints in global config and read one snapshot per resolution. An invocation may skip local reads via `--no-local`.
- Project aliases carry one credential reference with one approved Bitwarden cloud region. A direct UUID can be used with an external token. The external token overrides saved credentials, and region conflicts with mappings fail before authentication.
- Use the existing BWS adapter for read-only discovery and retain its managed, state-opt-out profile. Require official BWS 2.1+ within 2.x for authenticated alpha.2 workflows. Require a terminal for interactive token entry and use only native keychains for optional persistence.
- Setup can register multiple project UUIDs for one credential. If writing global metadata fails after saving a new token, attempt to remove the token while holding the update lock. Auth remove deletes the keychain item and preserves its regional reference so project mappings can continue with an external token or a replacement.
- Keep host-specific behavior explicit. Alpha.2 supports the US/EU cloud regions. A filesystem that cannot create a hard link returns an init error. Diagnostics identify failed authentication or discovery without forwarding upstream error text, so remote authentication and network failures may share one message.

See [configuration](../configuration.md) and [security](../security.md) for user-facing behavior.

The minimum Go version is 1.25.0 so the Windows dependency chain can use x/sys v0.44.0, which fixes GO-2026-5024. The affected symbol was unreachable in bwsenv. [Go vulnerability entry](https://pkg.go.dev/vuln/GO-2026-5024)

Use the macOS `security` executable directly to bound its runtime and keep the token out of argv. On Linux, require an existing D-Bus session rather than invoking a launcher through the keyring dependency. [Apple security tool manual](https://github.com/apple-oss-distributions/Security/blob/main/SecurityTool/macOS/security.1)
