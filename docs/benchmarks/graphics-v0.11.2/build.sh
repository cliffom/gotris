#!/bin/sh
# Run from the Gotris root. Each build has its own temporary vendor tree.
set -eu
tmp=$1
export GOWORK=off
rev=b6942e7599d966b49de8ee5c689cc791d57d4826
src=$(cd "$(dirname "$0")" && pwd)
for version in v0.11.1 v0.11.2; do
  base="$tmp/$version"
  mkdir -p "$base" "$tmp/results/$version"
  git archive "$rev" cmd go.mod go.sum docs/benchmarks/controller/prepare_display.py docs/benchmarks/periodic-input docs/benchmarks/window-allocations | tar -x -C "$base"
  (
    cd "$base"
    if [ "$version" = v0.11.2 ]; then
      go get github.com/cliffom/turbo-graphics@v0.11.2
      go mod tidy
    fi
    go mod verify
    test "$(go list -m -f '{{.Version}}' github.com/cliffom/turbo-graphics)" = "$version"
    go mod vendor
    win=vendor/github.com/cliffom/turbo-graphics/window.go
    cp "$win" "$tmp/$version-window.go.txt"
    cp cmd/gotris/performance_test.go "$tmp/$version-replay.go.txt"
    alloc=docs/benchmarks/window-allocations
    latency=docs/benchmarks/periodic-input
    python3 "$alloc/instrument.py"
    python3 "$src/counters.py"
    gofmt -w "$win" cmd/gotris/performance_test.go cmd/gotris/probe_test.go
    go test -mod=vendor -c -o "$tmp/$version.test" ./cmd/gotris

    # Restore the original files so only latency instrumentation is active.
    cp "$tmp/$version-window.go.txt" "$win"
    cp "$tmp/$version-replay.go.txt" cmd/gotris/performance_test.go
    mv cmd/gotris/probe_test.go "$tmp/$version-probe.go.txt"
    cp "$latency/display.go.txt" cmd/gotris/display.go
    python3 "$latency/instrument.py"
    gofmt -w "$win" cmd/gotris/performance_test.go cmd/gotris/display.go
    mode=stock
    if [ "$version" = v0.11.2 ]; then mode=periodic; fi
    go test -mod=vendor -c -o "$tmp/$mode.test" ./cmd/gotris
    for bin in "$tmp/$version.test" "$tmp/$mode.test"; do
      go version -m "$bin" | grep turbo-graphics
      (cd cmd/gotris && "$bin" -test.run '^Test(FixedTickTimers|FixedWindowInput|FocusReturn|FixedReplay|ControllerBindings|RenderHashes)$')
    done
  )
done
