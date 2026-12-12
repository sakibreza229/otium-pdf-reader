class Otium < Formula
  desc "Minimal, distraction-free PDF viewer for the Kitty terminal"
  homepage "https://github.com/sakibreza229/otium-pdf-reader"
  url "https://github.com/sakibreza229/otium-pdf-reader/archive/refs/tags/v1.1.0.tar.gz"
  sha256 "a226f5dfc377f278c316c2dc3509fe336208d6a431a4f784542f5181ac97e208"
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
