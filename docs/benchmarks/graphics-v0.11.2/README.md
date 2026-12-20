# Turbo Graphics v0.11.2 in Gotris

**At the game's 120 FPS cap, v0.11.2 allocated about 14% fewer Go heap bytes with both VSync settings.** Each 20-second replay still polled at about 120 Hz and uploaded the canvas 280 times. Periodic redraw reduced window `DrawImage` calls from 2,400 to 719.

[Turbo Graphics v0.11.2](https://github.com/cliffom/turbo-graphics/releases/tag/v0.11.2) skips up to three consecutive unchanged window draws. Gotris keeps `AnimateFixed` at 60 Hz with `MaxFPS: 120`. On macOS, VSync is off while a controller is connected and the window has focus. It returns on disconnect, focus loss or exit.

## Window allocations

Each link opens the run log. The 60 FPS rows use a benchmark-only cap. Tick p99 measures time between simulation updates. The window benchmark explicitly selects each VSync policy and plays the same scripted controls.

| MaxFPS | VSync | [v0.11.1](v0.11.1/) | [v0.11.2](v0.11.2/) | Change | Tick p99, old → new |
| ---: | --- | ---: | ---: | ---: | ---: |
| 120 | On | [76.73 MiB](v0.11.1/120-on-full.log) | [65.93 MiB](v0.11.2/120-on-full.log) | −14.1% | 17.13 → 17.28 ms |
| 120 | Off | [74.85 MiB](v0.11.1/120-off-full.log) | [64.11 MiB](v0.11.2/120-off-full.log) | −14.3% | 17.36 → 17.41 ms |
| 60 | On | [39.06 MiB](v0.11.1/60-on-full.log) | [34.56 MiB](v0.11.2/60-on-full.log) | −11.5% | 17.28 → 17.53 ms |
| 60 | Off | [38.10 MiB](v0.11.1/60-off-full.log) | [33.63 MiB](v0.11.2/60-off-full.log) | −11.7% | 17.60 → 17.58 ms |

The [allocation counters and stack totals](allocations.csv) put almost all of the 120 FPS savings in Ebitengine's Metal driver. With VSync on, allocations attributed to Metal fell from 34.98 to 24.26 MiB. With VSync off, they fell from 33.89 to 23.22 MiB. A mapped controller was present throughout the full profiles. Ebitengine's internal gamepad package accounted for about 16 MiB per 120 FPS run in both releases. The [earlier prototype profiles](../window-allocations/README.md) had no mapped controller, so their percentage savings use a smaller baseline.

None of the eight full profiles recorded a tick interval over 25 ms. The v0.11.2 120 FPS VSync-on run and the v0.11.1 60 FPS VSync-off run each had one catch-up tick. The other six had none. Two v0.11.2 attempts lost focus and were discarded before a successful rerun.

The VSync-on control at the default profiling rate confirmed the savings, from [76.62 MiB](v0.11.1/120-on-control.log) to [65.97 MiB](v0.11.2/120-on-control.log), down 13.9%.

## Controller latency at 120 FPS

Both releases registered all standard taps and the same number of short pulses. Average polling was 119.99 Hz on v0.11.1 and 119.88 Hz on v0.11.2. A controller was mapped throughout all eight runs, with the probe supplying scripted button states. Times below are in milliseconds.

| Press | Release | Received | Mean to update | Mean to presentation | Median | p95 | p99 |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 30 ms | v0.11.1 | 320/320 | 16.21 | 23.50 | 23.47 | 31.06 | 33.36 |
| 30 ms | v0.11.2 | 320/320 | 16.29 | 23.93 | 24.13 | 31.25 | 33.76 |
| 8 ms | v0.11.1 | 153/160 | 16.03 | 22.94 | 22.74 | 29.98 | 32.33 |
| 8 ms | v0.11.2 | 153/160 | 15.98 | 23.27 | 23.49 | 31.74 | 34.85 |

For standard taps, v0.11.2 averaged **0.43 ms longer** to presentation. The four paired differences were −0.22, +0.11, +0.51 and +1.31 ms. Mean time to update rose by 0.08 ms. The mean wait from drawing to presentation rose by 0.33 ms. For short pulses, the p95 rose by 1.75 ms and the p99 by 2.52 ms. On the 148 short pulses that both builds received, the mean paired difference was +0.19 ms. Four pairs on one machine leave uncertainty about the size and repeatability of these changes.

The analyzer calls v0.11.1 `stock` and v0.11.2 `periodic`. These are the official releases. See the [summary](input/summary.csv), [per-run timings](input/per-run.csv), [window counters](input/runs.csv), [individual presses](input/taps.csv) and [matched differences](input/pairs.csv). All received presses passed the action and draw checks. No presentation needed a fallback timestamp.

## Method and reproduction

Both builds used the same [Gotris revision](https://github.com/cliffom/gotris/tree/b6942e7599d966b49de8ee5c689cc791d57d4826), Apple M4 Max, macOS arm64, Go 1.27.5, Ebitengine v2.10.7 and 900 × 612 window. The [build script](build.sh) vendors each published release separately, with matching instrumentation. It applies no experimental renderer patches. Both releases passed the reference checks for all 216 frames.

- **Window allocations** use the [allocation probe](../window-allocations/probe.go.txt) with [separate counters](counters.py) for window draw callbacks and image submissions. Each process warmed up for 240 ticks and measured 1,200 ticks at 60 Hz. Cap and VSync combinations ran once each per version with Go memory profiling at rate 1. The 120 FPS VSync-on pair ran again in reverse order at the default sampling rate. The allocation table uses the change in `runtime.MemStats.TotalAlloc` during each replay. This measures Go heap traffic and excludes GPU memory and native allocations. The [stack profiles](profiles/) attribute each stack to the nearest game, library or Ebitengine subsystem.
- **Controller input** uses the [existing latency probe](../periodic-input/display.go.txt) with `MaxFPS: 120` and VSync off. Four rounds alternate which release runs first. Each build receives the same schedule within a pair, varying the press phase across rounds. The script substitutes left, right, rotate and hard-drop inputs before Turbo Graphics filters the sample. It checks the game response, a changed draw and an image submission before the next poll. It measures from scheduled press to the first valid Metal presentation timestamp after drawing. Controller hardware, transport and panel delays are excluded. Missed presses count toward detection rates only.

### Reanalyze the saved runs

From this directory, regenerate the CSVs and inspect the VSync-off allocation difference with the following commands. The [converter](../window-allocations/convert.go.txt) produced the pprof files from the matching compressed stack CSVs.

```sh
python3 compare.py
(cd input && python3 ../../periodic-input/analyze.py)
go tool pprof -top -cum -alloc_space -base=profiles/v0.11.1/120-off-full.pb.gz profiles/v0.11.2/120-off-full.pb.gz
```

### Run the comparison again

Run from the repository root on macOS with Go, Python 3 and Git. Keep each window focused and the controller connection stable. The [runner](run.sh) prints a temporary results path, builds both versions from the pinned revision and runs the ten allocation replays and eight input trials. Allow about six minutes.

```sh
sh docs/benchmarks/graphics-v0.11.2/run.sh
```
