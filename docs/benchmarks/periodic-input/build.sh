#!/bin/sh
# Run from repository root, writing only to a new temporary directory.
set -eu
src=$(cd "$(dirname "$0")" && pwd)
tmp=$1
mkdir "$tmp/game"
git archive bbc8c6d26db11a22ec71455ec504e692b082fe13 cmd go.mod go.sum docs/benchmarks/controller/prepare_display.py docs/benchmarks/window-allocations | tar -x -C "$tmp/game"
cd "$tmp/game"
export GOWORK=off
go mod vendor
cp "$src/display.go.txt" cmd/gotris/display.go
python3 "$src/instrument.py"
w=vendor/github.com/cliffom/turbo-graphics/window.go
gofmt -w cmd/gotris/display.go cmd/gotris/performance_test.go "$w"
for mode in stock periodic; do
 if [ "$mode" = periodic ]; then
   python3 docs/benchmarks/window-allocations/retained.py
   gofmt -w "$w"
   python3 docs/benchmarks/window-allocations/periodic.py
   gofmt -w "$w"
 fi
 cp "$w" "$tmp/$mode.go.txt"
 go test -mod=vendor -c -o "$tmp/$mode.test" ./cmd/gotris
 (cd cmd/gotris && "$tmp/$mode.test" -test.run '^Test(FixedTickTimers|FixedWindowInput|FocusReturn|FixedReplay|ControllerBindings|RenderHashes)$')
done
