#!/bin/sh
# Downloads a prebuilt release because building golangci-lint v2 from source needs a newer Go than this module targets.
set -eu

version=$1
dest=$2

os=$(go env GOOS)
arch=$(go env GOARCH)
ext=tar.gz
if [ "$os" = windows ]; then
	ext=zip
fi

name=golangci-lint-$version-$os-$arch
base=https://github.com/golangci/golangci-lint/releases/download/v$version

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

curl -sSfL -o "$tmp/$name.$ext" "$base/$name.$ext"
curl -sSfL -o "$tmp/checksums.txt" "$base/golangci-lint-$version-checksums.txt"

want=$(grep " $name.$ext\$" "$tmp/checksums.txt" | cut -d' ' -f1)
got=$(sha256sum "$tmp/$name.$ext" 2>/dev/null || shasum -a 256 "$tmp/$name.$ext")
if [ "${got%% *}" != "$want" ]; then
	echo "checksum mismatch for $name.$ext" >&2
	exit 1
fi

if [ "$ext" = zip ]; then
	unzip -q "$tmp/$name.$ext" -d "$tmp"
else
	tar -xzf "$tmp/$name.$ext" -C "$tmp"
fi

mkdir -p "$(dirname "$dest")"
mv "$tmp/$name/golangci-lint$(go env GOEXE)" "$dest"
