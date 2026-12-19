#!/bin/sh
set -eu
tmp=$1
shift
for item in "$@"; do
 mode=${item%.*}
 round=${item#*.}
 echo "$mode $round"
 for trial in 1 2 3; do
    if ROUND="$round" GOTRIS_PERF=display "$tmp/$mode.test" > "$item.tmp" 2>&1; then
       mv "$item.tmp" "$item.log"
       grep -E '^(probe|draws)' "$item.log"
       break
    fi
    tail -12 "$item.tmp"
    mv "$item.tmp" "$item.$trial.failed"
    if [ "$trial" = 3 ] || ! grep -q "interrupted" "$item.$trial.failed"; then exit 1; fi
 done
done
