# Turbo Graphics v0.4.1 and block rendering

The 120-step gameplay replay took **23.9% less time** and a 16-row stack took **34.2% less time** to redraw. Upgrading the library alone reduced replay time by 15.7%. Drawing each block with six rectangles saved another 9.7% relative to that intermediate build.

## What changed

Turbo Graphics v0.4.1 speeds up opaque rectangle fills and removes allocations from `Canvas.Clear`. Gotris uses [six rectangle fills](../../../cmd/gotris/draw.go) to draw each solid block, including the Next and Hold previews. Two wide bands form the sides. The other four rectangles draw the bottom edge, center, face and highlight. This removes both pixel loops and the `pixels` helper.

All three builds matched the [216 reference frames](../../../cmd/gotris/testdata/render_hashes.txt) and passed the incremental drawing test. A separate pixel comparison checked the old and new block renderers on v0.4.1 across seven colors, four sizes and three positions, including clipping at opposite corners. All 84 cases matched.

## Offscreen rendering

The middle column for v0.4.1 keeps the original block code to isolate the dependency upgrade. The final column compares the six-fill renderer against the v0.4.0 baseline. Times are medians of six 300 ms samples in microseconds per operation. Negative changes mean less time.

| Workload | [v0.4.0](micro-before.txt) | [v0.4.1, original blocks](micro-library.txt) | [v0.4.1, six fills](micro.txt) | Total change |
| --- | ---: | ---: | ---: | ---: |
| Build sprite cache | 18.517 | 17.997 | 17.883 | -3.4% |
| Empty field | 46.184 | 39.721 | 36.501 | -21.0% |
| 16-row stack | 94.175 | 80.591 | 62.005 | -34.2% |
| Four-row clear | 85.867 | 72.624 | 58.490 | -31.9% |
| Horizontal move | 3.725 | 3.370 | 2.969 | -20.3% |
| 120-step gameplay replay | 237.506 | 200.240 | 180.834 | -23.9% |
| Score panel | 3.337 | 2.961 | 3.018 | -9.6% |
| Sunset | 560.470 | 396.973 | 389.377 | -30.5% |
| Moonlight | 561.314 | 398.779 | 388.774 | -30.7% |
| Northern lights | 818.783 | 557.338 | 547.551 | -33.1% |
| Sunrise | 569.591 | 402.168 | 391.502 | -31.3% |
| Arcade glitch | 872.845 | 705.959 | 694.971 | -20.4% |

Each gameplay replay covers two seconds of simulated play. The field, stack, clear, move, replay and score benchmarks recorded zero allocations in every sample. Each scene change allocated 16 bytes once, except arcade glitch at 32 bytes in two allocations. These counts held across all three builds.

Building the sprite cache went from 44,025 bytes in 372 allocations to 43,595 bytes in 352 allocations with the dependency upgrade. These are startup allocations. The renderer continues to reuse the same sprites throughout play.

## Stress test

Each run forced 216,000 redraws, equivalent to one simulated hour. The first v0.4.0 run had 13 redraws over budget, all in its last two batches. The longest took 93.98 ms. These stalls inflated the baseline mean. To check their effect, both builds repeated the test in reverse order. The original runs remain in the [full comparison](comparison.txt).

Each batch covers 18,000 redraws. The mean and median use the 12 batch means. The p99 column shows the highest batch p99.

| Build and run | Mean (µs) | Median batch mean (µs) | Highest p99 (µs) | Longest (ms) | Over 16.67 ms |
| --- | ---: | ---: | ---: | ---: | ---: |
| [v0.4.0](before.txt) | 70.12 | 65.45 | 497.0 | 93.9762 | 13 |
| [v0.4.1](after.txt) | 46.66 | 46.65 | 63.2 | 0.2032 | 0 |
| [v0.4.0 repeat](soak-before.txt) | 63.49 | 63.50 | 79.5 | 1.4460 | 0 |
| [v0.4.1 repeat](soak-after.txt) | 45.89 | 45.75 | 62.0 | 0.1939 | 0 |

Neither repeat exceeded the frame budget. The six-fill build averaged 27.7% less time per redraw on the repeats.

The first full runs ended with 3,995,016 and 3,996,520 bytes of live Go heap respectively. Total allocations during the measured portion rose from 34,096 to 41,832 bytes. Both runs recorded only the 12 garbage collections requested by the harness. These figures cover the Go process after warm-up and exclude GPU memory.

### Follow-up on the 13 baseline stalls

**The results do not warrant a game code change.** Eight additional stress runs completed 1,728,000 redraws without exceeding the 16.67 ms budget. The slowest redraw took 1.2262 ms, about 7.4% of that budget. All four v0.4.0 follow-up runs stayed within budget too, so we cannot credit the upgrade with fixing the stalls.

In the [original baseline](before.txt), the median changed little even as the longest redraw reached 93.98 ms. For batches 1–10, the mean and median columns average the corresponding batch statistics. The longest redraw and over-budget count cover the whole group.

| Batches | Mean (µs) | Median (µs) | Longest (ms) | Over 16.67 ms |
| --- | ---: | ---: | ---: | ---: |
| 1–10 | 65.38 | 67.90 | 0.8187 | 0 |
| 11 | 68.80 | 67.90 | 25.9740 | 1 |
| 12 | 118.80 | 69.60 | 93.9762 | 12 |

Each build ran the [offscreen stress test](../../../cmd/gotris/performance_test.go) twice unchanged and twice with temporary instrumentation. The instrumented runs measured elapsed time and CPU time on the rendering thread for each redraw. The table lists the longest elapsed time in each run.

| Build | Standard runs (ms) | Instrumented runs (ms) | Redraws | Over 16.67 ms |
| --- | ---: | ---: | ---: | ---: |
| v0.4.0 (`9d98149`) | 0.8248, 0.3488 | 0.2279, 0.1767 | 864,000 | 0 |
| v0.4.1 (`b9aa927`) | 1.2262, 0.4930 | 0.3711, 0.1529 | 864,000 | 0 |

The offscreen test has no window to lose focus. At the checkpoints after batches 11 and 12, live heap was within 320 bytes of the batch 10 reading. The only garbage collections occurred between timed batches. A check of macOS logs found no corresponding thermal, memory-pressure or sleep event. None of the other 28 stress reports in the repository at `b9aa927` recorded a redraw over budget.

Temporary CPU scheduling contention is plausible. The original report contains only batch summaries, and the stalls did not recur with per-frame CPU timing, so the cause remains unconfirmed.

## Frame pacing

Each arrow compares v0.4.0 with v0.4.1 using six fills. The interval measures time between update starts. Game work measures the replay, update and canvas drawing. Neither captures input-to-display latency.

| Mode | Mean interval (ms) | p99 interval (ms) | Longest interval (ms) | p99 game work (ms) | Intervals over 25 ms |
| --- | ---: | ---: | ---: | ---: | ---: |
| Offscreen 60 Hz | 16.6665 → 16.6669 | 17.6432 → 17.6007 | 24.2117 → 17.6857 | 0.2174 → 0.2347 | 0 → 0 |
| Windowed uncapped | 4.1753 → 4.1732 | 5.5133 → 5.4366 | 12.5989 → 9.1978 | 0.1887 → 0.1340 | 0 → 0 |
| Windowed 60 Hz | 16.6667 → 16.6664 | 17.6112 → 17.5999 | 17.7227 → 18.0986 | 0.3404 → 0.2951 | 0 → 0 |

Both capped windows averaged 60.00 updates per second with 330 redraws in 1,200 intervals. Each other mode recorded 990 redraws in 3,600 intervals. Neither build had an interval over 25 ms. The p99 game work fell in both windowed modes and rose by 0.0173 ms offscreen. One run per mode gives limited evidence about small changes in frame pacing.

### Controlled replay

To check p99 separately, a temporary harness ran the [same gameplay replay](../../../cmd/gotris/performance_test.go) for all three builds in one process, following the [v0.4.0 investigation](../graphics-v0.4.0/README.md#follow-up-on-p99-game-work). Each build had its own canvas and game state. The harness timed each update separately, rotating through all six execution orders over successive 120-step cycles.

After 240 warm-up steps, each build ran 72,000 updates continuously and 3,600 on a shared 60 Hz clock. Times below are microseconds of game work per update.

| Mode | Build | p50 | p95 | p99 | Longest |
| --- | --- | ---: | ---: | ---: | ---: |
| continuous | v0.4.0 | 0.083 | 6.417 | 34.875 | 120.708 |
| continuous | v0.4.1 original blocks | 0.083 | 5.375 | 29.666 | 93.667 |
| continuous | v0.4.1 six fills | 0.083 | 5.125 | 23.791 | 94.875 |
| paced | v0.4.0 | 3.208 | 54.375 | 308.583 | 774.417 |
| paced | v0.4.1 original blocks | 3.292 | 46.500 | 263.416 | 659.917 |
| paced | v0.4.1 six fills | 3.125 | 43.584 | 248.750 | 706.750 |

The six-fill build reduced p99 game work by 31.8% in the continuous test and 19.4% on the shared clock. In the paced test, all 36 of its slowest updates occurred during a full repaint or a four-row collapse. The controlled comparison and the windowed runs both showed lower p99 game work. The different result in the standalone offscreen run illustrates the variation between runs.

## Reproduction

Measurements ran on December 19, 2026 UTC on an Apple M4 Max with macOS arm64, Go 1.27.5 and a 900 × 612 canvas.

- The [baseline](before.txt) used clean Gotris commit `9d98149` with Turbo Graphics v0.4.0.
- The intermediate build used the baseline source with only `go.mod` and `go.sum` updated to v0.4.1.
- The [final build](after.txt) added the six-fill block renderer. The report shows `9d98149-dirty` because those changes were local when measured.

Run `make bench-all` for the baseline and final builds, keeping each window focused. Run `make bench-compare` for the [comparison of the two full runs](comparison.txt). That comparison includes one sample per Go benchmark and the stress and pacing tests.

For the three-way comparison, build a separate test binary from each checkout. Run each once per round for six rounds, using each possible ordering once. The commands below build and sample one version.

```sh
go test -c -o /tmp/gotris.test ./cmd/gotris
/tmp/gotris.test -test.run '^$' -test.bench '^Benchmark(SpriteCache|Draw|DrawScore|Move|Gameplay|SkyChange)$' -test.benchtime=300ms -test.benchmem
```
