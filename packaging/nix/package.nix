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
    hash = "sha256-3KOFeZpblI0apmS2DLFOzeBM5hJo2xfSas8yD4mxvwQ=";
  };

  vendorHash = "sha256-CAhbDNqR/2B+eP2f7W250j+xHJcvtiaZX3G+tUAp8wA=";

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
