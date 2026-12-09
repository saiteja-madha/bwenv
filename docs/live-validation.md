# v2.0.0 live integration validation

The suite runs the built bwsenv executable against Bitwarden Secrets Manager Free in its US cloud region. Each GitHub-hosted runner uses checksum-pinned official BWS 2.1.0. The suite also runs locally using the same five settings and an explicitly enabled test. [Live suite setup](testing.md#automated-live-integration)

## Results at handoff

The fixed candidate is commit `5658174`. Linux passed the full live suite and verified there were no active fixtures left. The macOS and Windows jobs on the fixed candidate were queued at handoff. Both platforms reproduced the empty-list bug on the earlier candidate and passed its CRUD, shared-secret, runtime and synchronization checks. Do not mark the matrix complete until the two pending jobs finish. [Fixed-candidate run](https://github.com/saiteja-madha/bwenv/actions/runs/48427095687)

Offline verification passed `make verify`, `make compat`, race tests, golangci-lint, ShellCheck, actionlint, Windows test cross-compilation and vulnerability scans for Linux, macOS and Windows. The five release binaries were built locally and their checksums verified.

## Findings and changes

- Official BWS can return a successful empty secret array for a project outside the machine account's scope. bwsenv now checks project discovery before accepting an empty array, and rejects an inaccessible project before callers can list, sync, mutate or launch a child using that result. Offline tests distinguish authorized empty projects from access denials.
- Live project lists contained string project IDs, organization IDs, names and timestamps. Secret list and get responses contained string IDs, project IDs, keys, values, notes and timestamps. The checked-in fixtures reproduce the observed shape with fictional identifiers and timestamps, a placeholder name and key, and a redacted value. The comparison allows additional fields and requires the observed fields to retain their types. Synthetic malformed, timeout, empty, redaction and argument-boundary cases remain in the offline suite.
- A draft wire probe supplied output flags twice, which the official executable rejected. The corrected probe uses the adapter's existing JSON flags. [Initial run](https://github.com/saiteja-madha/bwenv/actions/runs/48426549291) · [Run that reproduced the permission issue](https://github.com/saiteja-madha/bwenv/actions/runs/48426686373)

## Coverage and isolation

The matrix verifies authentication rejection, project discovery, read-only and cross-project denial, CRUD, shared opt-in and override precedence, dotenv preview, diff, push, pull, export, templates and validation. It checks child arguments, stdin, stdout, stderr, exit status, clean environments and token removal. Separate offline tests check signal forwarding and Windows case-insensitive collisions.

The writer's project list must match the two named disposable projects and the reader must see only the primary project. Each job generates a unique app namespace and shared key suffix, checks for preexisting matches, and tracks cleanup only for exact fixture keys. Tests confirm that those keys disappear from the active listing. Cleanup leaves Bitwarden's normal Trash retention in effect. [Bitwarden secret deletion](https://bitwarden.com/help/secrets/#delete-a-secret)

The workflow is scoped to the upstream repository's `integration/bws-live` branch. The GitHub environment branch policy allows that branch only. Machine tokens become available only to the live test step. Logs contain fixture scope names, fixed diagnostics and sanitized field names. The suite does not upload raw responses or dotenv files.

## Remaining checks

Native keychain round trips, EU cloud behavior, hosted CodeQL for the final release candidate and installation from published GitHub and Homebrew assets are outside this run. BWS write values remain visible to local process inspectors while the official BWS subprocess is running. Publishing remains subject to maintainer approval. [Security model](security.md) · [Release guide](releasing.md)
