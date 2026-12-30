#!/bin/sh
# Writes the homebrew formula and scoop manifest for a release, using the
# checksums of the archives that release.sh already built.
set -eu

REPO="callmegautam/treegen"
DIST="dist"
OUT="${DIST}/packaging"
DESCRIPTION="Print a clean folder tree, or turn one back into files"
HOMEPAGE="https://github.com/${REPO}"

err() {
	echo "packaging: $*" >&2
	exit 1
}

[ $# -eq 1 ] || err "usage: ./packaging.sh vX.Y.Z"
tag=$1
version=${tag#v}
[ -f "${DIST}/checksums.txt" ] || err "${DIST}/checksums.txt not found, run release.sh first"

url() {
	echo "https://github.com/${REPO}/releases/download/${tag}/$1"
}

sum() {
	_sum=$(grep "  $1\$" "${DIST}/checksums.txt" | cut -d' ' -f1)
	[ -n "$_sum" ] || err "no checksum listed for $1"
	echo "$_sum"
}

darwin_amd64=$(sum treegen_darwin_amd64.tar.gz)
darwin_arm64=$(sum treegen_darwin_arm64.tar.gz)
linux_amd64=$(sum treegen_linux_amd64.tar.gz)
linux_arm64=$(sum treegen_linux_arm64.tar.gz)
windows_amd64=$(sum treegen_windows_amd64.zip)
windows_arm64=$(sum treegen_windows_arm64.zip)

mkdir -p "$OUT"

cat >"${OUT}/treegen.rb" <<FORMULA
class Treegen < Formula
  desc "${DESCRIPTION}"
  homepage "${HOMEPAGE}"
  version "${version}"
  license "MIT"

  on_macos do
    on_arm do
      url "$(url treegen_darwin_arm64.tar.gz)"
      sha256 "${darwin_arm64}"
    end
    on_intel do
      url "$(url treegen_darwin_amd64.tar.gz)"
      sha256 "${darwin_amd64}"
    end
  end

  on_linux do
    on_arm do
      url "$(url treegen_linux_arm64.tar.gz)"
      sha256 "${linux_arm64}"
    end
    on_intel do
      url "$(url treegen_linux_amd64.tar.gz)"
      sha256 "${linux_amd64}"
    end
  end

  def install
    bin.install "treegen"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/treegen --version")
  end
end
FORMULA

cat >"${OUT}/treegen.json" <<MANIFEST
{
  "version": "${version}",
  "description": "${DESCRIPTION}",
  "homepage": "${HOMEPAGE}",
  "license": "MIT",
  "architecture": {
    "64bit": {
      "url": "$(url treegen_windows_amd64.zip)",
      "hash": "${windows_amd64}"
    },
    "arm64": {
      "url": "$(url treegen_windows_arm64.zip)",
      "hash": "${windows_arm64}"
    }
  },
  "bin": "treegen.exe"
}
MANIFEST

echo "Wrote ${OUT}/treegen.rb and ${OUT}/treegen.json"
