# Standalone Turbo Graphics v0.9.2

**The 120-step gameplay replay took 3.9% less time than v0.6.0 and 2.2% less than v0.5.1 at the median.** The clearest gains were in drawing score labels and ghost tiles. All three versions averaged 60 updates per second in the paced replays.

## What changed

Gotris now imports [Turbo Graphics v0.9.2](https://github.com/cliffom/turbo-graphics/releases/tag/v0.9.2) from `github.com/cliffom/turbo-graphics`. The standalone library includes changes to sprite copying and dirty tracking. Gotris kept the [padded ghost sprites](../graphics-v0.5.1/README.md), block renderer and 60 Hz frame clock.

The [v0.6.0 run](before.txt) represents the working tree immediately before migration. It already used Turbo Graphics for gamepad snapshots and tracked disconnects in Gotris. The [v0.9.2 run](after.txt) uses the library's `Gamepad.Disconnected()` signal instead. The [v0.5.1 run](v0.5.1.txt) is a fresh build of the last documented version, which polled Ebitengine directly.

The two full comparisons cover [v0.6.0 to v0.9.2](comparison.txt) and [v0.5.1 to v0.9.2](comparison-v0.5.1.txt). Each includes a single sample of all 26 Go benchmarks. All three builds passed the tests, including the [216 reference frames](../../../cmd/gotris/testdata/render_hashes.txt) and incremental drawing checks.

## Offscreen rendering and input

Times are medians of six 300 ms samples per build in **nanoseconds per operation**. The last two columns compare v0.9.2 with each baseline. Lower times are better.

| Workload | [v0.5.1](micro-v0.5.1.txt) | [v0.6.0](micro-before.txt) | [v0.9.2](micro-after.txt) | vs. v0.6.0 | vs. v0.5.1 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Four ghost tiles | 211.85 | 213.8 | 196.6 | −8.0% | −7.2% |
| Move piece and ghost | 2,845.5 | 2,878 | 2,827.5 | −1.8% | −0.6% |
| 120-step replay | 181,061.5 | 184,378.5 | 177,100 | −3.9% | −2.2% |
| Empty field | 36,852.5 | 36,958 | 36,376 | −1.6% | −1.3% |
| 16-row stack | 62,299 | 63,061.5 | 62,530 | −0.8% | +0.4% |
| Four-row clear | 58,546 | 59,214.5 | 58,319 | −1.5% | −0.4% |
| Score labels | 3,052.5 | 3,041.5 | 2,755 | −9.4% | −9.7% |
| Build sprite cache | 19,062.5 | 18,572 | 18,042 | −2.9% | −5.4% |
| Controller disconnected | 117.1 | 120.4 | 122.25 | +1.5% | +4.4% |
| Controller idle | 117.7 | 171.25 | 169.4 | −1.1% | +43.9% |
| Controller moving | 120.9 | 174.2 | 172.35 | −1.1% | +42.6% |
| Shortcut locked | 91.655 | 92.98 | 92.735 | −0.3% | +1.2% |
| Shortcut unlocked | 2.279 | 3.733 | 4.1035 | +9.9% | +80.1% |

The [ghost and score benchmarks](../../../cmd/gotris/benchmark_test.go) ran faster on v0.9.2 than on either baseline in all six rounds. Even the slowest v0.9.2 ghost draw took 204.1 ns, below the fastest v0.6.0 draw at 209.6 ns. The gameplay replay was faster than v0.6.0 in each round, though the ranges overlapped (175–181 µs vs. 180–190 µs). One replay simulates two seconds of play.

All 26 benchmarks retained their allocation counts. Drawing, gameplay and input in the table used zero allocations. Building the sprite cache took 352 allocations and a median of 44,107 bytes per build on every version.

### Controller and shortcut timings

The largest change in [controller timings](../../../cmd/gotris/controller_test.go) occurred before the standalone migration. The v0.5.1 benchmark supplied a button mask and simulated device selection and press detection. From v0.6.0 onward, Gotris checks each standard button for pressed and held states after Turbo Graphics samples the device. Mapping a moving controller took about 172 ns on v0.9.2 and 174 ns on v0.6.0. These tests exclude physical device polling and input-to-display latency.

The unlocked sky shortcut took 9.9% longer than on v0.6.0, an increase of 0.37 ns per check. The locked shortcut, which scans for new key presses, changed by less than 1%.

## Stress test

Each build forced 216,000 redraws in 12 equal batches, equivalent to one simulated hour. All three runs recorded the 12 garbage collections requested by the harness. The memory figures cover the Go heap and exclude GPU memory.

| Metric | v0.5.1 | v0.6.0 | v0.9.2 |
| --- | ---: | ---: | ---: |
| Mean redraw (µs) | 46.275 | 47.100 | 47.808 |
| Longest redraw (ms) | 3.1955 | 0.3940 | 4.6335 |
| Redraws over 16.67 ms | 0 | 0 | 0 |
| Final live Go heap (bytes) | 3,994,776 | 4,001,200 | 4,001,344 |
| Bytes allocated after warm-up | 41,384 | 35,712 | 42,248 |

The first v0.9.2 run averaged 1.5% more time per redraw than v0.6.0. Its first five batches had p99 redraw times of 107.2–133.6 µs, compared with 54.3–64.2 µs for the last seven. We repeated the stress test in reverse order to check whether the higher times persisted.

| Repeat | Mean redraw (µs) | Range of batch p99s (µs) | Longest redraw (ms) | Bytes allocated after warm-up |
| --- | ---: | ---: | ---: | ---: |
| [v0.9.2](soak-after.txt) | 45.583 | 55.8–59.7 | 1.4015 | 40,952 |
| [v0.6.0](soak-before.txt) | 45.917 | 59.7–60.4 | 0.7058 | 43,544 |
| [v0.5.1](soak-v0.5.1.txt) | 45.792 | 59.2–59.9 | 0.2877 | 41,512 |

The early spike did not recur. Both the mean redraw time and bytes allocated after warm-up switched order between v0.6.0 and v0.9.2. Across the six runs, all 1,296,000 redraws finished within 16.67 ms.

## Frame pacing

Times are in milliseconds. The [replay](../../../cmd/gotris/performance_test.go) measures intervals between update starts and the time spent updating and drawing the game. The offscreen and uncapped modes each measured 3,600 intervals and 990 redraws. The 60 Hz window measured 1,200 intervals and 330 redraws. The replay supplies scripted controls, so it bypasses live controller handling.

| Replay | Version | Mean interval | p99 interval | Longest interval | Intervals >25 ms | p99 game work |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Offscreen, 60 Hz | v0.5.1 | 16.6668 | 17.6528 | 19.7235 | 0 | 0.1082 |
| Offscreen, 60 Hz | v0.6.0 | 16.6667 | 17.6361 | 21.8115 | 0 | 0.1029 |
| Offscreen, 60 Hz | v0.9.2 | 16.6668 | 18.0726 | 22.9265 | 0 | 0.1064 |
| Windowed, uncapped | v0.5.1 | 4.1721 | 4.6338 | 16.1461 | 0 | 0.0647 |
| Windowed, uncapped | v0.6.0 | 4.1732 | 4.9052 | 18.5066 | 0 | 0.0652 |
| Windowed, uncapped | v0.9.2 | 4.1661 | 4.6224 | 5.7028 | 0 | 0.0679 |
| Windowed, 60 Hz | v0.5.1 | 16.6667 | 17.6481 | 20.4986 | 0 | 0.1048 |
| Windowed, 60 Hz | v0.6.0 | 16.6667 | 17.6279 | 17.6637 | 0 | 0.0610 |
| Windowed, 60 Hz | v0.9.2 | 16.6673 | 17.6479 | 17.6789 | 0 | 0.1217 |

The offscreen p99 interval rose 0.4365 ms from v0.6.0 to v0.9.2, while p99 game work rose 0.0035 ms. In the 60 Hz window, the p99 interval differed by 0.0200 ms. No replay recorded an interval over 25 ms.

### Follow-up on p99 game work

In the first 60 Hz windowed run, p99 game work nearly doubled from 0.0610 ms to 0.1217 ms. We repeated the windowed replay in reverse order.

| Repeat | Mean interval (ms) | p99 interval (ms) | Longest interval (ms) | p99 game work (ms) |
| --- | ---: | ---: | ---: | ---: |
| [v0.9.2](native-after.txt) | 16.6667 | 17.5540 | 17.6848 | 0.3091 |
| [v0.6.0](native-before.txt) | 16.6672 | 17.6270 | 18.8414 | 0.3118 |
| [v0.5.1](native-v0.5.1.txt) | 16.6660 | 17.6353 | 20.0144 | 0.3072 |

All three repeats had higher p99 game work than their first runs. The gap between v0.9.2 and v0.6.0 reversed, with v0.9.2 taking 2.7 µs less at p99. Even the higher v0.9.2 result used only 1.85% of the 16.67 ms frame budget. These runs support keeping v0.9.2. They show no consistent regression in windowed game work.

## Reproduction

Measured on December 19, 2026 UTC with Go 1.27.5, an Apple M4 Max running macOS arm64 and a 900 × 612 canvas. Each version ran separately on the same machine.

1. Use clean Gotris commit `dc611fc` for v0.5.1. Use this upgrade's source for v0.9.2. In a separate copy of the upgrade, run `git apply --unidiff-zero docs/benchmarks/graphics-v0.9.2/v0.6.0.patch` from the repository root to reconstruct the [intermediate v0.6.0 build](v0.6.0.patch). Both local builds show `dc611fc-dirty` in the logs.
2. Run `go test -count=1 ./...` and `make bench-all` for v0.5.1, v0.6.0 and v0.9.2, in that order. Keep the windows focused until they close. For each comparison, put the two completed logs in a separate `benchmark-results/` directory with their original names and run `make bench-compare` from that checkout.
3. Build a test binary for each version and verify its dependency with `go version -m`. Run the command below once per binary per round. With A = v0.5.1, B = v0.6.0 and C = v0.9.2, the order was ABC, CBA, BCA, ACB, CAB, BAC.

```sh
go test -c -o /tmp/gotris.test ./cmd/gotris
go version -m /tmp/gotris.test
/tmp/gotris.test -test.run '^$' -test.bench '^Benchmark(SpriteCache|DrawGhost|Draw|Move|Gameplay|DrawScore|ControllerInput|Shortcut)$' -test.benchtime=300ms -test.benchmem
```

For the follow-up, run `GOTRIS_PERF=soak /tmp/gotris.test` for v0.9.2, v0.6.0 and v0.5.1, then run `GOTRIS_PERF=native /tmp/gotris.test` in the same order, using the corresponding binary each time.
