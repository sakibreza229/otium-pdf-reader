# otium

[![Release](https://img.shields.io/github/v/tag/sakibreza229/otium-pdf-reader?label=release&style=flat-square)](https://github.com/sakibreza229/otium-pdf-reader/releases)
[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.26%2B-00ADD8?style=flat-square)](go.mod)
[![Terminal: Kitty](https://img.shields.io/badge/terminal-Kitty-blueviolet?style=flat-square)](https://sw.kovidgoyal.net/kitty/)

A minimal, distraction-free PDF viewer for the **Kitty** terminal.
Just the page: no menus, no clutter, no extras. Fast, light, and out of your way.

`otium` renders PDF pages directly in your terminal using **MuPDF** (via `go-fitz`) and the **Kitty graphics protocol**, with double-buffered, flicker-free redraws. It supports fit-page and fit-width modes, smooth zooming and panning, margin trimming, color inversion, transparent page backgrounds, an in-viewer help overlay, and automatically remembers your last viewed page per document along with your status bar preference.

## Install

### Arch Linux

Download the `.pkg.tar.zst` package from the [Releases](https://github.com/sakibreza229/otium-pdf-reader/releases) page and install it with `pacman`:

```sh
sudo pacman -U otium-pdf-reader-0.1.0-1-x86_64.pkg.tar.zst
```

Or build locally from [packaging/arch/PKGBUILD](packaging/arch/PKGBUILD):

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

Build from [packaging/nix/package.nix](packaging/nix/package.nix):

```sh
# With flakes enabled (no NIX_PATH channel required)
nix build --impure --expr 'with import (builtins.getFlake "nixpkgs") {}; callPackage ./packaging/nix/package.nix {}'

# Or with a configured <nixpkgs> channel
nix-build -E 'with import <nixpkgs> {}; callPackage ./packaging/nix/package.nix {}'
```

### From Source

Requires Go 1.26+ and a C compiler (`gcc`/`clang`) for CGO:

```sh
make install
```

Builds a single binary (`otium`) and installs it to `~/.local/bin/otium`.

## Terminal Support

`otium` is built and tested only for the **Kitty** terminal; other terminals are untested and unsupported. `tmux` and `screen` are not supported because graphics usually do not pass through them. You will see a warning when running outside Kitty or inside `tmux`/`screen`.

Tested with Kitty 0.50.0. A recent Kitty is recommended.

## Usage

```sh
otium file.pdf
otium --help
otium --version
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

On Kitty 0.50.0 and newer, `T` uses indexed color with the terminal's default
foreground and grayscale-derived alpha. It follows light/dark theme changes
automatically, but converts colored content to monochrome. Use `t` for the
original full-color transparent mode, or `i` to manually invert the colors.
Terminals without indexed-color support fall back to the existing RGBA
transparency behavior (use `i` for contrast on dark backgrounds).

## Manual Test Checklist

- [ ] **Kitty**: open a multi-page PDF, verify crisp rendering, dim bottom status line (`page/total  zoom%`), and clean exit (`q` and `Ctrl+C` restore cursor and leave alternate screen).
- [ ] **Transparency**: use `T` with a text PDF on light and dark themes, switch themes while viewing, and verify `t` retains original colors. On older Kitty versions, check that `t` and `i` still work together.
- [ ] **Resize (`SIGWINCH`)**: resize the terminal window while viewing in fit-page and fit-width modes; verify the page re-fits and redraws cleanly without flicker.
- [ ] **Big PDF (200+ pages)**: open a 200-page PDF, jump with `G` / `g`, and step through pages with `n` / `p` / `Space`.
- [ ] **Rotated & mixed-size pages**: open a PDF with landscape/rotated pages and mixed page dimensions; verify orientation and aspect ratio are preserved.
- [ ] **Error cases**: run `otium` on a missing file, a non-PDF/corrupt file, and inside a terminal without Kitty graphics support (e.g. `xterm` or `tmux` without passthrough) and verify a clean error message and non-zero exit code.

## Author

Sakib Reza

## License

`AGPL-3.0-or-later`. Copyright (C) 2026 Sakib Reza. See [LICENSE](LICENSE) and [NOTICE](NOTICE).

## Issues

Found a problem? Open an issue at https://github.com/sakibreza229/otium-pdf-reader/issues.
