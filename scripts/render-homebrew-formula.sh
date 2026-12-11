#!/usr/bin/env bash
set -euo pipefail

version="${1:?usage: render-homebrew-formula.sh <version> <checksums> [output]}"
checksums="${2:?usage: render-homebrew-formula.sh <version> <checksums> [output]}"
output="${3:-Formula/bwsenv.rb}"
tag="$version"
[[ "$tag" == v* ]] || tag="v${tag}"
formula_version="${tag#v}"

[[ "$formula_version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || {
  printf 'invalid release version: %s\n' "$version" >&2
  exit 1
}
[[ -f "$checksums" ]] || {
  printf 'checksums file not found: %s\n' "$checksums" >&2
  exit 1
}

checksum() {
  local asset="$1"
  local value
  value="$(awk -v file="$asset" '$2 == file || $2 == "*" file { print $1; exit }' "$checksums")"
  [[ "$value" =~ ^[0-9a-fA-F]{64}$ ]] || {
    printf 'missing or invalid checksum for %s\n' "$asset" >&2
    exit 1
  }
  printf '%s' "$value" | tr '[:upper:]' '[:lower:]'
}

darwin_amd64="$(checksum bwsenv-darwin-amd64)"
darwin_arm64="$(checksum bwsenv-darwin-arm64)"
linux_amd64="$(checksum bwsenv-linux-amd64)"
linux_arm64="$(checksum bwsenv-linux-arm64)"

mkdir -p "$(dirname "$output")"
cat >"$output" <<EOF
class Bwsenv < Formula
  desc "App-scoped environments backed by Bitwarden Secrets Manager"
  homepage "https://github.com/saiteja-madha/bwsenv"
  version "$formula_version"
  license "MIT"
  head "https://github.com/saiteja-madha/bwsenv.git", branch: "main" do
    depends_on "go" => :build
  end

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/saiteja-madha/bwsenv/releases/download/$tag/bwsenv-darwin-arm64", using: :nounzip
      sha256 "$darwin_arm64"
    else
      url "https://github.com/saiteja-madha/bwsenv/releases/download/$tag/bwsenv-darwin-amd64", using: :nounzip
      sha256 "$darwin_amd64"
    end
  end

  on_linux do
    if Hardware::CPU.arm? && Hardware::CPU.is_64_bit?
      url "https://github.com/saiteja-madha/bwsenv/releases/download/$tag/bwsenv-linux-arm64", using: :nounzip
      sha256 "$linux_arm64"
    else
      url "https://github.com/saiteja-madha/bwsenv/releases/download/$tag/bwsenv-linux-amd64", using: :nounzip
      sha256 "$linux_amd64"
    end
  end

  def install
    if build.head?
      ldflags = %W[
        -s -w
        -X bwsenv/cmd.Version=#{version}
        -X bwsenv/cmd.Commit=#{version}
        -X bwsenv/cmd.Date=homebrew
      ]
      system "go", "build", *std_go_args(ldflags: ldflags), "."
    else
      binary = Dir["bwsenv-*"].first
      odie "release binary not found" unless binary
      chmod 0755, binary
      bin.install binary => "bwsenv"
    end
  end

  test do
    expected = build.head? ? version.to_s : "v#{version}"
    assert_match "bwsenv #{expected}", shell_output("#{bin}/bwsenv version")
    assert_match "completion", shell_output("#{bin}/bwsenv --help")
  end
end
EOF
