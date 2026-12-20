# otium

[![Release](https://img.shields.io/github/v/tag/sakibreza229/otium-pdf-reader?label=release&style=flat-square)](https://github.com/sakibreza229/otium-pdf-reader/releases)
[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.26%2B-00ADD8?style=flat-square)](go.mod)
[![Terminal: Kitty](https://img.shields.io/badge/terminal-Kitty-blueviolet?style=flat-square)](https://sw.kovidgoyal.net/kitty/)

A minimal, distraction-free PDF viewer for the **Kitty** terminal.
Just the page: no menus, no clutter, no extras.

`otium` renders PDF pages right inside Kitty using MuPDF (`go-fitz`) and the Kitty graphics protocol. It supports fit-page and fit-width modes, zooming, panning, margin trimming, color inversion, transparent backgrounds (for both light and dark PDFs), a help overlay, and remembers your last page and status bar setting per file.

## Dependencies

- **Runtime**: **Kitty** (v0.50.0+ recommended for theme-aware transparency) and `glibc` on Linux. MuPDF is statically linked via `go-fitz`, so no extra PDF libraries are needed at runtime.
- **Build from source**: **Go 1.26+**, a C compiler (`gcc` or `clang`) for CGO, `make`, and `curl` / `tar` (or `git`).

## Install

### Arch Linux

AUR registration is currently closed, so `otium` isn't on the AUR yet. Grab the `.pkg.tar.zst` package from the [Releases](https://github.com/sakibreza229/otium-pdf-reader/releases) page and install it with `pacman`:

```sh
curl -fsSLO https://github.com/sakibreza229/otium-pdf-reader/releases/download/v3.1.2/otium-pdf-reader-3.1.2-1-x86_64.pkg.tar.zst
sudo pacman -U otium-pdf-reader-3.1.2-1-x86_64.pkg.tar.zst
```

Or build the package yourself from [packaging/arch/PKGBUILD](packaging/arch/PKGBUILD):

```sh
cd packaging/arch
makepkg -si
```

### Homebrew

```sh
brew tap sakibreza229/otium
brew install otium
```

### Nix

Run or build directly with flakes:

```sh
nix run github:sakibreza229/otium-pdf-reader -- file.pdf
# or build locally:
nix build
```

Or with a `<nixpkgs>` channel using [packaging/nix/package.nix](packaging/nix/package.nix):

```sh
nix-build -E 'with import <nixpkgs> {}; callPackage ./packaging/nix/package.nix {}'
```

### Other Distros

Official packages for **Fedora**, **Debian**, **Gentoo**, and other distros are coming soon. (If you're on Fedora and want to build an RPM yourself in the meantime, there's a spec file in [packaging/fedora/otium-pdf-reader.spec](packaging/fedora/otium-pdf-reader.spec).)

### From Source

You'll need **Go 1.26+** and a C compiler (`gcc` or `clang`) for CGO.

Download the `v3.1.2` source tarball with `curl`, extract it, and install to `~/.local/bin/otium`:

```sh
curl -fsSL https://github.com/sakibreza229/otium-pdf-reader/archive/refs/tags/v3.1.2.tar.gz | tar -xz
cd otium-pdf-reader-3.1.2
make install VERSION=3.1.2
```

Or clone the repo if you want the latest `main`:

```sh
git clone https://github.com/sakibreza229/otium-pdf-reader.git
cd otium-pdf-reader
make install
```

Make sure `~/.local/bin` is in your `PATH`.

## Terminal Support

`otium` is built for **Kitty** only. Other terminals aren't supported, and `tmux` / `screen` don't work cleanly since graphics passthrough gets in the way. Tested on Kitty 0.50.0+.

## Usage

```sh
otium file.pdf
otium --help
otium --version
```

## Desktop Entry (Optional)

`otium` doesn't ship a `.desktop` file, but if you want it to show up in **"Open With..."** menus for PDFs in file managers on Linux, create `~/.local/share/applications/otium.desktop`:

```ini
[Desktop Entry]
Type=Application
Name=otium
Comment=Minimal PDF viewer for Kitty
Exec=kitty -- otium %f
Terminal=false
Categories=Office;Viewer;
MimeType=application/pdf;
```

Then refresh the desktop database:

```sh
update-desktop-database ~/.local/share/applications
```

## Keys

| Key | Action |
| --- | --- |
| `n` / `Space` / `PageDown` | Next page |
| `p` / `PageUp` | Previous page |
| `g` / `G` | First / last page |
| `j` / `Down` | Scroll down (next page at the bottom) |
| `k` / `Up` | Scroll up (previous page at the top) |
| `Left` / `Right` | Pan left / right |
| `+` / `=` | Zoom in |
| `-` | Zoom out |
| `0` | Fit page |
| `w` | Fit width / fit page |
| `i` | Invert colors |
| `m` | Trim margins |
| `t` | Full-color transparency |
| `T` | Theme-aware monochrome transparency |
| `s` | Status line |
| `h` | Toggle help overlay |
| `q` / `Ctrl+C` | Quit |

Both `t` and `T` automatically detect light and dark PDF backgrounds. On Kitty 0.50.0+, `T` uses indexed color (`f=16`) mapped to your terminal's foreground color so text adapts live when you switch light/dark themes. Use `t` when you want to keep original page colors, or `i` to invert manually. Older Kitty versions fall back to RGBA transparency (`t`).

## Credits

Pet sprites in `assets/` are from [kyrie25/spicetify-oneko](https://github.com/kyrie25/spicetify-oneko).

## Author

Sakib Reza

## License

`AGPL-3.0-or-later`. Copyright (C) 2026 Sakib Reza. See [LICENSE](LICENSE) and [NOTICE](NOTICE).

## Issues

Found a bug? Open an issue at https://github.com/sakibreza229/otium-pdf-reader/issues.
