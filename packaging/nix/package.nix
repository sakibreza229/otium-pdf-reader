{
  lib,
  buildGoModule,
  fetchFromGitHub,
}:

buildGoModule rec {
  pname = "otium-pdf-reader";
  version = "0.1.0";

  src = fetchFromGitHub {
    owner = "sakibreza229";
    repo = "otium-pdf-reader";
    rev = "v${version}";
    # Replace with actual SRI hash on first Nix build
    hash = lib.fakeHash;
  };

  # Replace with actual Go vendor SRI hash on first Nix build
  vendorHash = lib.fakeHash;

  env.CGO_ENABLED = "1";

  ldflags = [
    "-s"
    "-w"
    "-X main.version=${version}"
  ];

  postInstall = ''
    mv "$out/bin/otium-pdf-reader" "$out/bin/otium"
    install -Dm644 LICENSE NOTICE -t "$out/share/licenses/${pname}"
    install -Dm644 README.md -t "$out/share/doc/${pname}"
  '';

  meta = {
    description = "Minimal, distraction-free PDF viewer for the Kitty terminal";
    homepage = "https://github.com/sakibreza229/otium-pdf-reader";
    license = lib.licenses.agpl3Plus;
    mainProgram = "otium";
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
