#!/bin/sh
# Downloads the matching firca-setup, checks it against SHA256SUMS and runs it.
set -eu

repo="acikyer/firca"
base="https://github.com/$repo/releases/latest/download"

case "$(uname -s)" in
  Darwin) os=macos ;;
  Linux) os=linux ;;
  *) echo "Unsupported system: $(uname -s)" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  arm64|aarch64) arch=arm64 ;;
  x86_64|amd64) arch=amd64 ;;
  *) echo "Unsupported CPU: $(uname -m)" >&2; exit 1 ;;
esac

name="firca-setup-$os-$arch"
dir="$(mktemp -d)"
trap 'rm -rf "$dir"' EXIT

curl -fsSL -o "$dir/$name" "$base/$name"
curl -fsSL -o "$dir/SHA256SUMS" "$base/SHA256SUMS"

expected="$(grep " $name\$" "$dir/SHA256SUMS" | cut -d' ' -f1)"
if [ -z "$expected" ]; then echo "No checksum listed for $name" >&2; exit 1; fi
if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "$dir/$name" | cut -d' ' -f1)"
else
  actual="$(shasum -a 256 "$dir/$name" | cut -d' ' -f1)"
fi
if [ "$expected" != "$actual" ]; then echo "Checksum mismatch for $name" >&2; exit 1; fi

chmod +x "$dir/$name"
"$dir/$name" "$@"
