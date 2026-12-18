#!/bin/sh
# Run from the repository root with the scratch directory used for the replays.
set -eu
dir=$(cd "$1" && pwd)
mkdir "$dir/latency"
cp "$dir/current/"*.go "$dir/current/go.mod" "$dir/current/go.sum" "$dir/latency/"
cp docs/benchmarks/audio/latency.go.txt "$dir/latency/latency_test.go"
cp -R "$(go env GOMODCACHE)/github.com/ebitengine/oto/v3@v3.5.0" "$dir/oto"
chmod u+w "$dir/oto" "$dir/oto/driver_darwin.go"
(cd "$dir/oto" && git apply --unidiff-zero -) < docs/benchmarks/audio/oto.patch
cd "$dir/latency"
go mod edit -replace=github.com/ebitengine/oto/v3=../oto
go test -c -o ../latency-20ms.test .
# Keep the game and sound samples identical. Oto uses its default when size is 0.
sed 's/BufferSize: 20 \* time.Millisecond/BufferSize: 0 * time.Millisecond/' sound.go > default.tmp
cmp -s sound.go default.tmp && exit 1
mv default.tmp sound.go
go test -c -o ../latency-default.test .
