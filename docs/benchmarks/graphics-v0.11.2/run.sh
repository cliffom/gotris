#!/bin/sh
set -eu
src=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
echo "Results in $tmp/results"
sh "$src/build.sh" "$tmp"
alloc="$tmp/v0.11.1/docs/benchmarks/window-allocations"
latency="$tmp/v0.11.1/docs/benchmarks/periodic-input"
cd "$tmp/results"
for name in 120-on-full 120-off-full 60-on-full 60-off-full 120-on-control; do
  case "$name" in
    120-on-full|60-on-full) versions="v0.11.1 v0.11.2" ;;
    *) versions="v0.11.2 v0.11.1" ;;
  esac
  for version in $versions; do
    echo "$version $name"
    (cd "$version" && sh "$alloc/run.sh" "$tmp/$version.test" "$name")
  done
done
python3 "$src/compare.py"
mkdir input
cd input
sh "$latency/run.sh" "$tmp" stock.1 periodic.1 periodic.2 stock.2 stock.3 periodic.3 periodic.4 stock.4
python3 "$latency/analyze.py"
cat summary.csv
