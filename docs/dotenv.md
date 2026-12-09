# Dotenv lifecycle

Push, diff and pull work with the selected application's own keys. Export uses the effective environment and accepts the shared preference.

    bwsenv diff --file .env
    bwsenv push --file .env --dry-run
    bwsenv push --file .env
    bwsenv pull --file .env.local
    bwsenv export --include-shared

Push and diff use an explicit `--file`, the configured dotenv path, or `.env` in the current directory. Use `--file -` for standard input. Input files must be regular files and the final filename cannot be a symbolic link. Diff reports local-only, remote-only, changed and unchanged keys. Use `diff --json` for automation.

Push parses the entire input before authentication. It creates local-only keys, updates changed keys, skips unchanged keys and preserves remote-only keys. `--prune` authorizes deleting remote-only app keys after successful upserts. An empty input with `--prune` targets every app-owned key. Preview with `--dry-run` first. Remote writes are sequential and can partially complete. A failed operation may have reached Bitwarden, so inspect the project before retrying.

Pull requires an explicit or configured destination. It prompts before overwriting an existing file unless `--overwrite` is supplied. The receiver rejects symbolic links and special files. It stages the result in the destination directory and uses no-clobber creation or atomic replacement where supported. New files get owner-only mode on Unix and inherit directory permissions on Windows. The destination directory and filesystem must support the requested operation. Abrupt termination during staging can leave a private temporary file.

Export prints plaintext to stdout. Pull never imports shared keys. Pushing a file made with shared export can create application-owned overrides for those names, while leaving the shared records untouched.

The format accepts UTF-8 assignments, optional `export` prefixes and comments, LF and CRLF, and single- or double-quoted multiline values. Single quotes are literal. Double quotes support escaped quotes, backslashes, dollar signs, newlines, carriage returns and tabs. There is no shell evaluation or variable interpolation. Duplicate keys, malformed quotes and null bytes fail. Rendered data round-trips through the bwsenv parser. Import existing dotenv files using these rules and use a dotenv parser to consume exported files.
