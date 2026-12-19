#!/bin/sh
set -eu

repository=ygorPaulo074/layer-oriented-architecture
base=https://github.com/$repository/releases

case "$(uname -s)" in
  Linux) goos=linux ;;
  Darwin) goos=darwin ;;
  *)
    echo "Unsupported operating system: $(uname -s)" >&2
    exit 1
    ;;
esac

case "$(uname -m)" in
  x86_64 | amd64) goarch=amd64 ;;
  aarch64 | arm64) goarch=arm64 ;;
  *)
    echo "Unsupported architecture: $(uname -m)" >&2
    exit 1
    ;;
esac

version=${VERSION:-}
if [ -z "$version" ]; then
  latest=$(curl -fsSL --proto '=https' --proto-redir '=https' \
    -o /dev/null -w '%{url_effective}' "$base/latest")
  case "$latest" in
    "https://github.com/$repository/releases/tag/"*) version=${latest##*/} ;;
    *)
      echo "Could not determine the latest release from GitHub." >&2
      exit 1
      ;;
  esac
fi

if ! printf '%s\n' "$version" | grep -Eq '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'; then
  echo "VERSION must be a semantic release tag such as v1.2.3." >&2
  exit 1
fi

archive_name=arch-lod_${version#v}_${goos}_${goarch}.tar.gz
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT HUP INT TERM

curl -fsSL --proto '=https' --proto-redir '=https' \
  "$base/download/$version/$archive_name" -o "$tmp/$archive_name"
curl -fsSL --proto '=https' --proto-redir '=https' \
  "$base/download/$version/checksums.txt" -o "$tmp/checksums.txt"

expected=$(awk -v file="$archive_name" '$2 == file { print $1 }' "$tmp/checksums.txt")
if ! printf '%s\n' "$expected" | grep -Eq '^[[:xdigit:]]{64}$'; then
  echo "No valid SHA-256 checksum found for $archive_name." >&2
  exit 1
fi
if command -v sha256sum >/dev/null 2>&1; then
  actual=$(sha256sum "$tmp/$archive_name" | awk '{ print $1 }')
elif command -v shasum >/dev/null 2>&1; then
  actual=$(shasum -a 256 "$tmp/$archive_name" | awk '{ print $1 }')
else
  echo "Neither sha256sum nor shasum is available to verify the download." >&2
  exit 1
fi
if [ "$actual" != "$expected" ]; then
  echo "SHA-256 checksum verification failed for $archive_name." >&2
  exit 1
fi

tar -xzf "$tmp/$archive_name" -C "$tmp" arch-lod
install_dir=${HOME:?HOME must be set}/.local/bin
mkdir -p "$install_dir"
install -m 755 "$tmp/arch-lod" "$install_dir/arch-lod"
printf 'Installed arch-lod %s to %s/arch-lod\n' "$version" "$install_dir"

case ":${PATH-}:" in
  *":$install_dir:"*) ;;
  *)
    printf 'Add %s to PATH to run arch-lod from a new shell.\n' "$install_dir" >&2
    ;;
esac
