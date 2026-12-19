#!/bin/sh
# Run from the Gotris repository on macOS. Writes only under a new temporary directory.
set -eu
src=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
mkdir "$tmp/game" "$tmp/results"
echo "Results in $tmp/results"
git archive ae65898ebb37e283c865c0a62ed96fe3aefa0ff1 cmd go.mod go.sum | tar -x -C "$tmp/game"
cd "$tmp/game"
export GOWORK=off
go mod vendor
python3 "$src/instrument.py"
cp "$src/probe.go.txt" cmd/gotris/probe_test.go
gofmt -w cmd/gotris/performance_test.go vendor/github.com/cliffom/turbo-graphics/window.go
go test -mod=vendor -c -o "$tmp/profile.test" ./cmd/gotris
python3 "$src/retained.py"
gofmt -w vendor/github.com/cliffom/turbo-graphics/window.go
go test -mod=vendor -c -o "$tmp/retained.test" ./cmd/gotris
python3 "$src/periodic.py"
gofmt -w vendor/github.com/cliffom/turbo-graphics/window.go
go test -mod=vendor -c -o "$tmp/periodic.test" ./cmd/gotris
cd "$tmp/results"
sh "$src/run.sh" "$tmp/profile.test" 60-on-full 120-on-full 120-off-full 60-off-full 120-on-control 60-on-control
sh "$src/run.sh" "$tmp/retained.test" 120-on-retained 120-off-retained
sh "$src/run.sh" "$tmp/periodic.test" 120-off-periodic 120-on-periodic
python3 "$src/analyze.py" > breakdown.txt
cat breakdown.txt
