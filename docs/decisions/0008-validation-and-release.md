# ADR 0008 · Validation and release preparation

Accepted for v2.0.0.

Check required names and non-empty values against the child environment after inheritance, filtering and token removal. Run reads trusted validation rules automatically. Reading an example is an explicit run option, so ordinary injection remains independent of dotenv files. Restricting validation to the selected subset requires an explicit override.

Generate templates from names only. Reuse no-clobber file creation for templates. Reject symbolic-link dotenv inputs to avoid accidentally pushing data from a linked file.

Generate a SHA-256 manifest for the complete platform matrix and provide dependency notices with binary releases. Use the same checksum generator for offline release preparation and the publishing workflow. A local preparation run has no publishing side effects.

Live Bitwarden acceptance requires a maintainer-provided disposable project. Offline integration fixtures exercise the command boundary before that check.
