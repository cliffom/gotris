# Turbo Graphics v0.5.1 and ghost sprites

**Drawing the four ghost tiles took 31.9% less time.** Moving a vertical I and its ghost took 4.1% less time. The 120-step gameplay replay took 0.6% longer at the median, with overlapping sample ranges. The improvement was clearest when drawing the ghost in isolation.

## What changed

[Turbo Graphics v0.5.1](https://github.com/cliffom/turbo-go/pull/262) processes four source pixels at a time for fully visible 2× sprites and canvases at least eight pixels wide. The original 11×11 ghost outline qualifies, but each row leaves three pixels to draw individually. [Gotris now pads each row](../../../cmd/gotris/draw.go) with a transparent column on the right. All 12 source pixels fit into three groups. The 22×22 visible outline and its position in the 28×28 cell stay the same.

All three builds matched the [216 reference frames](../../../cmd/gotris/testdata/render_hashes.txt) and passed the incremental rendering test. A separate check verified every pixel in a cell for all seven padded ghost colors, including the transparent margin.

## Offscreen rendering

Times are medians of six 300 ms samples per build in **nanoseconds per operation**. The unpadded v0.5.1 column isolates the library upgrade. The last column compares the padded build with the v0.5.0 baseline.

| Workload | [v0.5.0](micro-before.txt) | [v0.5.1, original ghosts](micro-library.txt) | [v0.5.1, padded ghosts](micro-after.txt) | Total change |
| --- | ---: | ---: | ---: | ---: |
| Four ghost tiles | 300.20 | 236.35 | 204.55 | −31.9% |
| Move piece and ghost | 2,848.5 | 2,807 | 2,733 | −4.1% |
| Gameplay replay | 174,242.5 | 175,068.5 | 175,238 | +0.6% |
| Empty field | 34,610 | 35,128 | 34,871.5 | +0.8% |
| 16-row stack | 59,492 | 59,613 | 59,381.5 | −0.2% |
| Four-row clear | 56,222.5 | 56,612 | 56,198.5 | <0.1% decrease |
| Score labels | 2,816.5 | 2,858 | 2,892 | +2.7% |
| Build sprite cache | 17,225.5 | 17,390.5 | 17,390 | +1.0% |

The upgrade alone reduced ghost draw time by 21.3%. Padding saved another 13.5% relative to the unpadded v0.5.1 build. Both improvements held in all six rounds. [BenchmarkDrawGhost](../../../cmd/gotris/benchmark_test.go) draws four cached tiles. `BenchmarkMove` also updates game state, clears the previous positions and draws the active piece.

Rendering and gameplay stayed allocation-free in these samples. Building the sprite cache at startup still took 352 allocations. Median bytes allocated per build rose from 43,595 to 44,107, an increase of 512 bytes including temporary storage. The seven extra columns hold 308 bytes of pixel data in total (7 sprites × 11 pixels × 4 bytes).

## Stress test

Each build completed an hour of simulated play. All 216,000 forced redraws in each run finished within the 16.67 ms frame budget. Both runs recorded the 12 garbage collections requested by the harness.

| Metric | v0.5.0 | v0.5.1 with padding |
| --- | ---: | ---: |
| Mean redraw (µs) | 43.475 | 43.975 |
| Longest redraw (ms) | 0.1500 | 1.3314 |
| Redraws over budget | 0 | 0 |
| Final live Go heap (bytes) | 3,996,264 | 3,996,040 |
| Bytes allocated after warm-up | 33,664 | 34,944 |

## Frame pacing

Each pair shows the full runs in milliseconds, v0.5.0 → v0.5.1 with padding. Intervals measure the time between update starts. Game work covers the replay, game update and canvas drawing. Neither measures input-to-display latency.

| Replay | Updates | Mean interval | p99 interval | Longest interval | p99 game work |
| --- | ---: | ---: | ---: | ---: | ---: |
| Offscreen, 60 Hz | 3,600 | 16.6666 → 16.6668 | 17.6062 → 17.5791 | 19.3637 → 19.0453 | 0.2958 → 0.3009 |
| Windowed, uncapped | 3,600 | 6.9577 → 4.1720 | 7.8819 → 5.2881 | 32.9118 → 13.7966 | 0.2156 → 0.1363 |
| Windowed, 60 Hz | 1,200 | 16.6667 → 16.6663 | 17.6131 → 17.5128 | 17.6694 → 18.1337 | 0.2975 → 0.3263 |

To check the large difference in uncapped intervals, both windowed modes ran again in reverse order with the padded build first.

| Repeat | Mean interval (ms) | p99 interval (ms) | Longest interval (ms) | p99 game work (ms) |
| --- | ---: | ---: | ---: | ---: |
| Uncapped [before](uncapped-before.txt) → [after](uncapped-after.txt) | 4.2097 → 4.1901 | 7.5150 → 5.4531 | 14.4073 → 26.2918 | 0.1638 → 0.1488 |
| 60 Hz [before](native-before.txt) → [after](native-after.txt) | 16.6667 → 16.6667 | 17.5932 → 17.6077 | 17.6777 → 17.6866 | 0.3090 → 0.3066 |

The 40% drop in mean uncapped interval did not repeat. The v0.5.0 baseline alone moved from 6.96 ms to 4.21 ms. The cause is unclear, so the comparison does not establish a throughput gain of that size. Each build recorded one uncapped interval over 25 ms across its two runs.

### Follow-up on p99 game work

**The results support keeping v0.5.1 and the padded ghost sprites.** In the first 60 Hz windowed comparison, p99 game work rose from 0.2975 to 0.3263 ms, a 9.7% increase. When the builds ran in reverse order, v0.5.1 took slightly less time than v0.5.0 at p99 (0.3066 vs. 0.3090 ms).

Even the higher v0.5.1 result used only 1.96% of the 16.67 ms frame budget. All four runs averaged 60 updates per second, with no intervals over 25 ms. The reversal is consistent with normal run-to-run variation and gives no reason to optimize further.

## Reproduction

The runs used an Apple M4 Max on macOS arm64, Go 1.27.5 and a 900 × 612 canvas on December 19, 2026 UTC.

1. Run `make bench-all` at clean Gotris commit `db2e9a2` for the [v0.5.0 baseline](before.txt).
2. Repeat with Turbo Graphics v0.5.1, ghost padding and `BenchmarkDrawGhost` for the [upgraded run](after.txt). The local changes account for the `-dirty` suffix. Run `make bench-compare` for the [full comparison](comparison.txt). It lists the new benchmark as added because the clean baseline predates it.
3. For the three-way comparison, keep the new benchmark in all three builds. Use the baseline `draw.go` with v0.5.0 and v0.5.1, then the padded `draw.go` with v0.5.1. Compile a separate test binary for each build. Run each binary once per round, using all six possible orders across six rounds.

The commands below build and sample one version.

```sh
go test -c -o /tmp/gotris.test ./cmd/gotris
/tmp/gotris.test -test.run '^$' -test.bench '^Benchmark(SpriteCache|DrawGhost|Draw|Move|Gameplay|DrawScore)$' -test.benchtime=300ms -test.benchmem
```

For the windowed repeats, run `GOTRIS_PERF=uncapped /tmp/gotris.test` and `GOTRIS_PERF=native /tmp/gotris.test` with the corresponding test binaries. Keep each window focused until it closes.
