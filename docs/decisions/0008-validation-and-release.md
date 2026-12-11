# ADR 0008 · Validation and release preparation

Accepted for v2.0.0.

Check required names and non-empty values against the child environment after inheritance, filtering and token removal. Run reads trusted validation rules automatically. Reading an example is an explicit run option, so ordinary injection remains independent of dotenv files. Restricting validation to the selected subset requires an explicit override.

Generate templates from names only. Reuse no-clobber file creation for templates. Reject symbolic-link dotenv inputs to avoid accidentally pushing data from a linked file.

Generate a SHA-256 manifest for the complete platform matrix and provide dependency notices with binary releases. Use the same checksum generator for offline release preparation and the publishing workflow. A local preparation run has no publishing side effects.

Render the stable Homebrew formula with the tagged commit's generator so asset names match the release checksums even if the generator on `main` differs.

Build published binaries with the pinned release toolchain. Go 1.26.12 includes the Windows filesystem fix for GO-2026-6604. The module still supports Go 1.25.0.

Live Bitwarden acceptance requires maintainer-provided disposable projects. Offline integration fixtures exercise the command boundary before that check.
