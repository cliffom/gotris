# Gotris frame clock vs. AnimateFixed at 60 Hz

This report covers Turbo Graphics v0.9.2. Use Gotris revision `4ed5f45` to reproduce the uncapped runs below. The [v0.11.0 report](../graphics-v0.11.0/README.md) covers the switch to a 120 FPS window cap.

**Keep the Gotris frame clock.** Both clocks averaged 60 updates per second. With VSync on, `AnimateFixed` used about 3.9 times as much Go allocation volume and more than twice the CPU time in each comparison. It improved the p99 update interval in the first pass but fell behind in the second. With the macOS controller setting, it consistently reduced the p99 interval by about 0.8 ms at a much higher CPU and allocation cost.

## Windowed results

Each link opens the raw log. Timings describe intervals between update starts. Every run drew 330 times except Fixed 2 with VSync off, which batched one catch-up tick and drew 329 times. That run also had the only two intervals above 25 ms.

| Run | VSync | Mean (ms) | p99 (ms) | Max (ms) | >25 ms | p99 work (ms) | Allocated (MiB) | GCs | CPU (s) |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| [Gotris 1](native.1.txt) | On | 16.6667 | 17.6139 | 17.9150 | 0 | 0.1057 | 30.22 | 6 | 1.57 |
| [Fixed 1](fixed.1.txt) | On | 16.6653 | 16.8892 | 20.8050 | 0 | 0.0716 | 117.45 | 22 | 3.43 |
| [Gotris 2](native.2.txt) | On | 16.6664 | 17.6234 | 24.9066 | 0 | 0.2438 | 30.25 | 6 | 3.82 |
| [Fixed 2](fixed.2.txt) | On | 16.6679 | 20.8235 | 21.7843 | 0 | 0.2318 | 117.47 | 22 | 8.12 |
| [Gotris 1](native-pad.1.txt) | Off | 16.6667 | 17.6198 | 18.1997 | 0 | 0.0619 | 29.29 | 6 | 1.45 |
| [Fixed 1](fixed-pad.1.txt) | Off | 16.6662 | 16.7777 | 16.8709 | 0 | 0.0843 | 4587.22 | 828 | 68.38 |
| [Gotris 2](native-pad.2.txt) | Off | 16.6667 | 17.6373 | 21.4818 | 0 | 0.2598 | 29.31 | 6 | 3.65 |
| [Fixed 2](fixed-pad.2.txt) | Off | 16.6663 | 16.8392 | 27.6748 | 2 | 0.0857 | 4572.68 | 827 | 69.43 |

The largest cost appeared with VSync off. Each fixed-rate run allocated about 4.5 GiB over 20 seconds, compared with 29 MiB for Gotris. The post-collection live heap grew by less than 70 KiB in both fixed-rate controller runs. Most of the allocated memory was reclaimed, at the cost of more than 800 collections per run.

[Turbo Graphics' fixed scheduler](https://github.com/cliffom/turbo-graphics/blob/v0.9.2/fixed.go) limits simulation ticks. Its [window loop](https://github.com/cliffom/turbo-graphics/blob/v0.9.2/window.go) still polls input and presents the retained texture on early display frames. With VSync disabled and no wait inside the callback, that loop can run as fast as the system allows. The 60 Hz game work alone misses this cost.

Revisit `AnimateFixed` if the window loop gains an independent presentation limit. Before a switch, test controller latency, slow frames and reconnection. Fixed updates can batch up to 15 ticks at 60 Hz and can report a disconnect after a controller has already reconnected. Gotris currently skips missed deadlines and checks for a disconnect only when the controller is absent.

## How the comparison works

Measured December 19, 2026 on an Apple M4 Max running macOS arm64, Go 1.27.5, Turbo Graphics v0.9.2 and Ebitengine v2.10.7. Each run opened a 900 × 612 window, warmed up for 240 updates and measured the next 1,200 intervals. The second pass reversed the order of the first. One repeat of `native-pad` lost focus and was discarded. The table includes its uninterrupted rerun.

- **Gotris** uses `AnimateWithOptions` and [`frameClock.wait`](../../../cmd/gotris/main.go). The callback waits for its next deadline before updating. This also limits how often the window loop runs.
- **Fixed** calls `AnimateFixed(60, …)` without a second limiter. It updates once per tick and draws once after each batch, comparing against the last displayed game state. The [replay test](../../../cmd/gotris/performance_test.go) checks game state and pixels against the original path, including 15-tick batches and a cycle reset.
- **Controller mode** calls [`controllerDisplay.update(true)`](../../../cmd/gotris/controller.go) on each update to exercise the macOS VSync policy without requiring a device. Both modes use the same scripted controls and fixed simulation steps. The live game uses elapsed time capped at 100 ms. These runs exclude audio and live input mapping and do not measure tap-to-display latency.

The interval runs from one update start to the next. Game work covers the replay, simulation and canvas drawing, with each batch's drawing time charged to its last tick. It excludes display processing and waiting. Go allocation volume and collection counts are differences between memory checkpoints after warm-up and at the end. Both checkpoints force a collection. Process CPU time sums user and system time from `/usr/bin/time -p`, including startup, warm-up and shutdown. It can exceed wall time across multiple cores.

## Reproduce

Build once from the repository root. Keep each window focused and leave its size unchanged. A focus interruption aborts the replay. The two `-pad` modes require macOS. Omit them to compare the default presentation settings elsewhere.

```sh
dir=$(mktemp -d)
go test -c -o "$dir/gotris.test" ./cmd/gotris
for run in native.1 fixed.1 native-pad.1 fixed-pad.1 fixed-pad.2 native-pad.2 fixed.2 native.2; do
    GOTRIS_PERF="${run%.*}" /usr/bin/time -p "$dir/gotris.test" > "$dir/$run.txt" 2>&1 || break
done
echo "$dir"
```
