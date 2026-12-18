#!/bin/sh
# Run from the repository root on macOS. All edits are in temporary exports.
set -eu
dir=$(mktemp -d)
echo "Results in $dir"
mkdir "$dir/before" "$dir/current"
git archive ac48442 -- '*.go' go.mod go.sum testdata | tar -x -C "$dir/before"
git archive ca23201 -- '*.go' go.mod go.sum testdata | tar -x -C "$dir/current"
for v in before current; do
  (cd "$dir/$v" && go test -c -o "../$v.test" . && "../$v.test")
done
for pair in 1 2 3; do
  for v in before current current before; do
    "$dir/$v.test" -test.run '^$' -test.bench . -test.benchmem -test.benchtime=300ms >> "$dir/micro-$v.txt"
  done
done
for v in current before; do
  GOTRIS_PERF=soak "$dir/$v.test" > "$dir/soak-$v.txt"
done
GOTRIS_PERF=paced "$dir/current.test" > "$dir/paced.txt"

# Prepare the instrumented builds after the offscreen tests.
python3 docs/benchmarks/controller/prepare_native.py "$dir"
for v in before current; do
  (cd "$dir/native-$v" && gofmt -w native_test.go performance_test.go sound.go && go test -c -o "../native-$v.test" .)
done
cp -R "$dir/current" "$dir/display"
(cd "$dir/display" && go mod vendor)
python3 docs/benchmarks/controller/prepare_display.py "$dir/display"
(cd "$dir/display" && go test -c -o ../display.test .)
sh docs/benchmarks/audio/prepare_latency.sh "$dir"
cp docs/benchmarks/mute/toggle.go.txt "$dir/current/toggle_test.go"
(cd "$dir/current" && go test -run '^$' -bench '^BenchmarkMuteToggle$' -count=6 -benchtime=300ms -benchmem .) > "$dir/toggle.txt"

# Native runs must stay focused.
GOTRIS_PERF=display "$dir/display.test" > "$dir/display.log"
python3 docs/benchmarks/controller/display.py "$dir/display.log" > "$dir/display.csv"
for run in before keyboard on muted toggle toggle-repeat muted-repeat on-repeat keyboard-repeat before-repeat; do
  mode=${run%-repeat}
  v=current
  pad=1
  case "$mode" in
    before) v=before; mode=on; pad=0 ;;
    keyboard) mode=on; pad=0 ;;
  esac
  echo "Replaying $run"
  GOTRIS_PERF=audio MUTE_MODE="$mode" PAD="$pad" "$dir/native-$v.test" > "$dir/native-$run.txt" 2>&1
done
for mode in uncapped native; do
  GOTRIS_PERF="$mode" "$dir/current.test" > "$dir/$mode.txt"
done
for size in default 20ms; do
  "$dir/latency-$size.test" -test.run '^TestOutputTiming$' -test.timeout 30s -test.v > "$dir/latency-$size.txt" 2>&1
done
