#!/bin/sh
set -eu

# Test packaging/arch/PKGBUILD locally in a clean temporary directory using a
# tarball of the current working tree.
REPO_ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT

PKGVER=$(sed -n 's/^pkgver=//p' "$REPO_ROOT/packaging/arch/PKGBUILD")
PKGNAME=otium-pdf-reader
TARBALL="$TMP_DIR/$PKGNAME-$PKGVER.tar.gz"

git -C "$REPO_ROOT" archive --format=tar.gz --prefix="$PKGNAME-$PKGVER/" -o "$TARBALL" HEAD
SUM=$(sha256sum "$TARBALL" | awk '{print $1}')

sed "s/^sha256sums=.*/sha256sums=('$SUM')/" "$REPO_ROOT/packaging/arch/PKGBUILD" > "$TMP_DIR/PKGBUILD"

cd "$TMP_DIR"
makepkg -f
