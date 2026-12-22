#!/bin/bash
# Run on macOS. A tag selects the game source, including for old releases
# that predate this packaging script. Without a tag, test the current commit.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
tag=${1:-v0.0.0}
if [[ ! $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
    echo "Expected a version tag like v0.1.0" >&2
    exit 1
fi
ref=HEAD
if [[ $# -gt 0 ]]; then
    ref="refs/tags/$tag"
fi
commit=$(git rev-parse --verify "$ref^{commit}")
echo "Packaging $tag from $commit"
version=${tag#v}
version=${version%%-*}
icon="$root/cmd/gotris/icon.png"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/src" "$work/dist"
git archive "$commit" | tar -x -C "$work/src"
cd "$work/src"
notice="$work/src/NOTICE"
if [[ ! -f "$notice" ]]; then
    # Older tags still ship the current gopher icon.
    notice="$root/NOTICE"
fi
export GOWORK=off
go mod verify
make check

# Generate resources only in the temporary export. The original game code
# and module files come from the selected commit on every platform.
go run github.com/tc-hib/go-winres@v0.3.3 simply \
    --arch amd64,arm64 --out cmd/gotris/rsrc --icon "$icon" \
    --manifest gui --product-name Gotris --file-description Gotris \
    --file-version "$version" --product-version "$version"

build() {
    echo "Building $1/$2"
    CGO_ENABLED=0 GOOS="$1" GOARCH="$2" go build -trimpath -mod=readonly \
        -ldflags="-s -w ${4:-}" -o "$3" ./cmd/gotris
}

for arch in amd64 arm64; do
    build darwin "$arch" "$work/gotris-$arch"
    build windows "$arch" "$work/Gotris.exe" -H=windowsgui
    zip -qj "$work/dist/gotris-$tag-windows-$arch.zip" "$work/Gotris.exe" "$notice"

    linux="gotris-$tag-linux-$arch"
    mkdir "$work/$linux"
    build linux "$arch" "$work/$linux/gotris"
    cp "$root/packaging/gotris.desktop" "$notice" "$work/$linux/"
    sips -z 256 256 "$icon" --out "$work/$linux/gotris.png" >/dev/null
    COPYFILE_DISABLE=1 tar -czf "$work/dist/$linux.tar.gz" -C "$work" "$linux"
done

cd "$work"
app=Gotris.app/Contents
mkdir -p "$app/MacOS" "$app/Resources" Gotris.iconset
cp "$notice" "$app/Resources/"
lipo -create gotris-amd64 gotris-arm64 -output "$app/MacOS/Gotris"
lipo "$app/MacOS/Gotris" -verify_arch x86_64
lipo "$app/MacOS/Gotris" -verify_arch arm64
for size in 16 32 128 256 512; do
    base="Gotris.iconset/icon_${size}x$size"
    sips -z "$size" "$size" "$icon" --out "$base.png" >/dev/null
    sips -z "$((size*2))" "$((size*2))" "$icon" --out "$base@2x.png" >/dev/null
done
iconutil -c icns Gotris.iconset -o "$app/Resources/Gotris.icns"
sed "s/@VERSION@/$version/g" "$root/packaging/Info.plist" > "$app/Info.plist"
plutil -lint "$app/Info.plist"
codesign --force --sign - --timestamp=none Gotris.app
codesign --verify --strict --all-architectures Gotris.app
ditto -c -k --norsrc --keepParent Gotris.app "dist/gotris-$tag-macos-universal.zip"

cd dist
for arch in amd64 arm64; do
    unzip -p "gotris-$tag-windows-$arch.zip" NOTICE | cmp "$notice" -
    tar -xOzf "gotris-$tag-linux-$arch.tar.gz" "gotris-$tag-linux-$arch/NOTICE" | cmp "$notice" -
done
unzip -p "gotris-$tag-macos-universal.zip" Gotris.app/Contents/Resources/NOTICE | cmp "$notice" -
shasum -a 256 *.zip *.tar.gz > SHA256SUMS
out="$root/bin/release/$tag"
mkdir -p "$out"
cp *.zip *.tar.gz SHA256SUMS "$out/"
echo "Packages saved to $out"
