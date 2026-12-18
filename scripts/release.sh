#!/bin/sh
# Builds the binaries of a version into dist/release/, with SHA256SUMS. Publishing
# is manual: attach the files to a "v<version>" release on GitHub.
set -eu
cd "$(dirname "$0")/.."
out=dist/release
rm -rf "$out"
mkdir -p "$out"
for target in windows/amd64 windows/arm64 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  os=${target%/*} arch=${target#*/} ext=
  [ "$os" = windows ] && ext=.exe
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w" -o "$out/arch-lod-$os-$arch$ext" ./cmd/arch-lod
done
(cd "$out" && sha256sum arch-lod-* > SHA256SUMS)
ls -l "$out"
