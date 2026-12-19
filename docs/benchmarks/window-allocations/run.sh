#!/bin/sh
set -eu
bin=$1
shift
for name in "$@"; do
 cap=${name%%-*}
 mode=fixed
 case "$name" in *-off-*) mode=fixed-pad;; esac
 debug=memprofilerate=1
 case "$name" in *-control*) debug=memprofilerate=524288;; esac
 echo "Starting $name"
 for trial in 1 2 3; do
   if CAP=$cap GODEBUG=$debug OUT="$name" GOTRIS_PERF=$mode "$bin" > "$name.log" 2>&1; then
      head -4 "$name.log"
      break
   fi
   tail -5 "$name.log"
   mv "$name.log" "$name.$trial.failed"
   if [ "$trial" = 3 ]; then
     echo "Replay failed after three attempts: $name" >&2
     exit 1
   fi
 done
done
