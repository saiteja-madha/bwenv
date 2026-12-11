class Bwsenv < Formula
  desc "App-scoped environments backed by Bitwarden Secrets Manager"
  homepage "https://github.com/saiteja-madha/bwenv"
  license "MIT"
  head "https://github.com/saiteja-madha/bwenv.git", branch: "main"

  depends_on "go" => :build

  def install
    ldflags = %W[
      -s -w
      -X bwsenv/cmd.Version=#{version}
      -X bwsenv/cmd.Commit=#{version}
      -X bwsenv/cmd.Date=homebrew
    ]
    system "go", "build", *std_go_args(ldflags: ldflags), "."
  end

  test do
    assert_match "bwsenv #{version}", shell_output("#{bin}/bwsenv version")
  end
end
