#!/bin/sh
# From the Gotris root on macOS.
set -eu
src=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
mkdir "$tmp/results"
echo "Results in $tmp/results"
sh "$src/build.sh" "$tmp"
cd "$tmp/results"
sh "$src/run.sh" "$tmp" stock.1 periodic.1 periodic.2 stock.2 stock.3 periodic.3 periodic.4 stock.4
python3 "$src/analyze.py"
