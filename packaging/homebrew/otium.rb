class Otium < Formula
  desc "Minimal, distraction-free PDF viewer for the Kitty terminal"
  homepage "https://github.com/sakibreza229/otium-pdf-reader"
  url "https://github.com/sakibreza229/otium-pdf-reader/archive/refs/tags/v0.1.0.tar.gz"
  sha256 "7c82897e4fd1b32ba23f26b6840529c4dc4ba2e4aa7c4be16c26f044384d6da0"
  license "AGPL-3.0-or-later"
  head "https://github.com/sakibreza229/otium-pdf-reader.git", branch: "main"

  depends_on "go" => :build

  def install
    ldflags = %W[
      -s -w
      -X main.version=#{version}
    ]
    system "go", "build", *std_go_args(ldflags:)
    prefix.install "LICENSE", "NOTICE"
    doc.install "README.md"
  end

  test do
    assert_match "otium #{version}", shell_output("#{bin}/otium --version")
  end
end
