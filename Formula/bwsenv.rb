class Bwsenv < Formula
  desc "App-scoped environments backed by Bitwarden Secrets Manager"
  homepage "https://github.com/saiteja-madha/bwsenv"
  version "2.0.0"
  license "MIT"
  head "https://github.com/saiteja-madha/bwsenv.git", branch: "main" do
    depends_on "go" => :build
  end

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/saiteja-madha/bwsenv/releases/download/v2.0.0/bwsenv-darwin-arm64", using: :nounzip
      sha256 "cac802bbc117d32ec0f6b5dc78212659be7d1060797a2fd312a5e815c4a7434c"
    else
      url "https://github.com/saiteja-madha/bwsenv/releases/download/v2.0.0/bwsenv-darwin-amd64", using: :nounzip
      sha256 "c60ea77c573e44c4a8eaa44c9a3a58147d82d99da2661b8739d0b23eedde9287"
    end
  end

  on_linux do
    if Hardware::CPU.arm? && Hardware::CPU.is_64_bit?
      url "https://github.com/saiteja-madha/bwsenv/releases/download/v2.0.0/bwsenv-linux-arm64", using: :nounzip
      sha256 "5d8b4c67f470913fe22f00357ea6340a64c12ba857ba399f005470daf9b8d14f"
    else
      url "https://github.com/saiteja-madha/bwsenv/releases/download/v2.0.0/bwsenv-linux-amd64", using: :nounzip
      sha256 "e03be7a3856ea9df88996092411c1bd06bd2c6a191ae19259fea4c4ea1cf28ce"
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
