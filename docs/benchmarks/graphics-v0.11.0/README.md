# Turbo Graphics v0.11.0 in Gotris

Gotris now runs `AnimateFixed` at 60 Hz with `MaxFPS: 120`. Both fixed replays averaged 60 updates per second. Neither needed a catch-up tick or had an update interval longer than 25 ms. The window cap brought controller-mode allocations down from [about 4.5 GiB on uncapped v0.9.2](../animate-fixed/README.md) to 57.44 MiB over 20 seconds. With VSync on, the fixed loop still allocated about twice as much as the original clock.

## Window pacing

Each run warmed up for 240 updates, then measured 1,200 intervals between update starts. All four runs redrew the canvas 330 times. Allocation and collection counts cover the measured window, including the forced collection at the final checkpoint.

| Version and loop | VSync | Mean (ms) | p99 (ms) | Max (ms) | p99 work (ms) | Allocated (MiB) | GCs |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| [v0.9.2 original](before.txt) | On | 16.6672 | 18.3335 | 20.7657 | 0.0630 | 30.67 | 6 |
| [v0.11.0 original](after.txt) | On | 16.6662 | 17.6330 | 23.7688 | 0.2971 | 30.23 | 6 |
| [v0.11.0 fixed](after.txt) | On | 16.6658 | 17.4621 | 17.5993 | 0.3054 | 59.17 | 11 |
| [v0.11.0 fixed with controller policy](fixed-pad.txt) | Off | 16.6657 | 17.5158 | 21.6899 | 0.2948 | 57.44 | 11 |

On macOS, Gotris disables VSync when a controller is connected and the window is focused. It restores VSync on focus loss, disconnect or exit. The controller replay forces this policy with scripted controls. Work covers simulation and canvas drawing. It excludes waiting, presentation, audio and live input mapping.

## Controller latency

Two separate macOS runs injected timed left, right, rotate and hard-drop presses before Turbo Graphics filtered gamepad input. Each run varied the press timing within a tick. The probe used the live update and draw callbacks, checked the resulting actions and measured from scheduled press to the first subsequent Metal presentation with a valid timestamp. VSync was off. These software measurements exclude controller hardware, wireless transport and panel response.

| Press length | Received | Mean to update | Mean to presentation | p95 to presentation |
| --- | ---: | ---: | ---: | ---: |
| 30 ms | 160/160 | 16.43 ms | 21.88 ms | 29.37 ms |
| 8 ms | 76/80 | 16.36 ms | 21.48 ms | 28.58 ms |

The four missed pulses fell between polls. All sampled presses produced a visible game change. One 30 ms press used the next presentation timestamp because the first was unavailable. See the [individual samples](taps.csv) and [summary](latency.csv). Latency statistics include only received presses.

## Other benchmarks

The [full comparison](comparison.txt) includes 26 Go benchmarks, the forced-redraw soak, offscreen pacing and the uncapped window. The gameplay benchmark took 180.9 µs per operation, down from 193.7 µs. Gameplay, movement and controller input remained at zero allocations per operation. These are single runs, so small timing changes may reflect run-to-run variation.

Across 216,000 forced redraws, mean work went from 0.0468 to 0.0470 ms. The longest redraw increased from 3.27 to 12.59 ms. A [second soak](soak-repeat.txt) averaged 0.0453 ms and peaked at 0.336 ms. All stayed within the 16.67 ms tick budget.

## Reproduction

Measured December 19, 2026 on an Apple M4 Max, macOS arm64, Go 1.27.5 and Ebitengine v2.10.7 with a 900 × 612 window. The baseline came from a Git archive of `4ed5f45`, so its revision field reads `unknown`. The upgraded run used that revision with the working tree changes. Two attempts at the upgraded original-clock stage lost focus and were discarded. The saved run combines the completed stages with clean reruns of the remaining window stages.

Run from the repository root and keep each window focused. The separate `fixed-pad` replay requires macOS. The latency probe used an instrumented scratch build with the [Metal observer](../controller/prepare_display.py) and runs separately from these benchmarks.

```sh
go test -count=1 ./...
make bench-all
tmp=$(mktemp -d)
go test -c -o "$tmp/gotris.test" ./cmd/gotris
GOTRIS_PERF=fixed-pad "$tmp/gotris.test"
GOTRIS_PERF=soak "$tmp/gotris.test"
```

The original clock remains in the test binary for `native` and `paced`. The new `fixed` stage uses the game's update rate and window cap. Both replays preserve the original 16,666,666 ns simulation step so the workload and reference pixels stay comparable. Live gameplay distributes fractional nanoseconds across ticks to keep gravity and locking on time. [Loop tests](../../../cmd/gotris/main_test.go) cover timer boundaries, buffered taps, reconnection, focus interruptions and batched drawing.
