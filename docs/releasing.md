# Building and installing bwsenv

## Local release preparation

    make verify
    GOTOOLCHAIN=go1.26.12 make release-prep VERSION=v2.0.0

This builds five binaries in `dist/`, writes their SHA-256 manifest and distribution notices, and generates a stable Homebrew formula using those checksums. The local command does not create tags or publish anything.

## Installation from a published release

Use the [repository releases](https://github.com/saiteja-madha/bwsenv/releases) to download the matching binary and `checksums.txt`. Verify with `sha256sum -c checksums.txt --ignore-missing` on Linux or compare the binary's SHA-256 using `shasum -a 256` on macOS and `Get-FileHash -Algorithm SHA256` on Windows. The installer script automates matching and verification on macOS and Linux. Download and review `install.sh`, then run:

    BWSENV_VERSION=v2.0.0 bash install.sh

On Windows, download the verified `bwsenv-windows-amd64.exe` and add its directory to PATH. For Homebrew source builds, use the repository's `Formula/bwsenv.rb` with `--HEAD`. The stable binary formula becomes available after publishing and merging the generated formula. Existing v1 releases contain differently named assets.

## Publishing

The release workflow listens for `v*` tags. It generates checksums and provenance for binaries named `bwsenv-<os>-<arch>`. An authorized tag push publishes the release and its distribution notices. Stable tags generate a Homebrew formula update once the release exists. Test the installer and formula against the published assets when the release is available.

The GitHub repository retains its current address.

Merge the release candidate into `main` and confirm its hosted checks before pushing the authorized tag. The stable formula is rendered using the tagged commit's tooling and checksums, then proposed in a separate pull request against `main`.
