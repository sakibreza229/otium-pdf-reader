{
  description = "A minimal, distraction-free PDF viewer for the Kitty terminal";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (pkgs: rec {
        otium = pkgs.callPackage ./packaging/nix/package.nix { flakeSrc = self; };
        default = otium;
      });

      apps = forAllSystems (pkgs: rec {
        otium = {
          type = "app";
          program = "${self.packages.${pkgs.stdenv.hostPlatform.system}.otium}/bin/otium";
        };
        default = otium;
      });

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = with pkgs; [
            go
            gcc
          ];
        };
      });
    };
}
