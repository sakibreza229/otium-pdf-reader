class Otium < Formula
  desc "Minimal, distraction-free PDF viewer for the Kitty terminal"
  homepage "https://github.com/sakibreza229/otium-pdf-reader"
  url "https://github.com/sakibreza229/otium-pdf-reader/archive/refs/tags/v2.2.0.tar.gz"
  sha256 "cffa46cd303b2c2a33526e7109728295ded1cc162b6011234db4cd767f1eabe0"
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
