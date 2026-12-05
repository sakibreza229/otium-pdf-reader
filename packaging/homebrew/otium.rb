class Otium < Formula
  desc "Minimal, distraction-free PDF viewer for the Kitty terminal"
  homepage "https://github.com/sakibreza229/otium-pdf-reader"
  url "https://github.com/sakibreza229/otium-pdf-reader/archive/refs/tags/v0.1.0.tar.gz"
  sha256 "dd897ee22b4f187b9cf55a451b3399fe05b83cbf9b5a6939f05f28ca5654d733"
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
