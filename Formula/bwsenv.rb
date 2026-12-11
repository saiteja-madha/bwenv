class Bwsenv < Formula
  desc "App-scoped environments backed by Bitwarden Secrets Manager"
  homepage "https://github.com/saiteja-madha/bwsenv"
  version "2.0.1"
  license "MIT"
  head "https://github.com/saiteja-madha/bwsenv.git", branch: "main" do
    depends_on "go" => :build
  end

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/saiteja-madha/bwsenv/releases/download/v2.0.1/bwsenv-darwin-arm64", using: :nounzip
      sha256 "36459cd8e8a09212713595ef1f7690fe28f401a5241fffe53681a44a5a9d3760"
    else
      url "https://github.com/saiteja-madha/bwsenv/releases/download/v2.0.1/bwsenv-darwin-amd64", using: :nounzip
      sha256 "dea3c9afb793a8f477a0633b4b3b5db7f6c4cb93690679eda20a43254ccb4735"
    end
  end

  on_linux do
    if Hardware::CPU.arm? && Hardware::CPU.is_64_bit?
      url "https://github.com/saiteja-madha/bwsenv/releases/download/v2.0.1/bwsenv-linux-arm64", using: :nounzip
      sha256 "109347d9e68b3b722e1eed0ab87bf1d0a2c55aff7bcd6124762558ce8ef8ff02"
    else
      url "https://github.com/saiteja-madha/bwsenv/releases/download/v2.0.1/bwsenv-linux-amd64", using: :nounzip
      sha256 "0e4d9f897008df62c503709554f1110833ee256f5c627a71c4572415b4f27f63"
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
