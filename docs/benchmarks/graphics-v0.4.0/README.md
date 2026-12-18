# Turbo Graphics v0.4.0 and glitch lettering

Gotris retained **30.5 KiB less artwork in memory** and spent **50.6% less time building the cache**. Switching to the arcade glitch scene took an extra 32 µs, bringing the median to 0.889 ms. The gameplay replay stayed allocation-free.

The renderer now uses one 5×7 canvas for the arcade glitch tiles. It clears and draws each glyph, then calls `DrawCanvas` at 2× scale. The screen keeps the tile when the canvas is reused. Only a backdrop repaint needs this work. The glitch scene first appears at level 13 or via a manual switch.

The [font renderer](../../../cmd/gotris/font.go) and [glitch background](../../../cmd/gotris/sky.go) share the same glyph drawing code. Gameplay lettering, title layers and ghost outlines keep their cached sprites. Both versions matched all [216 reference frames](../../../cmd/gotris/testdata/render_hashes.txt), including the glitch scene, and passed the incremental drawing test.

## Startup and memory

[BenchmarkSpriteCache](../../../cmd/gotris/benchmark_test.go) builds the artwork once per operation. The v0.3.0 build created 12 fonts and seven ghost outlines. The v0.4.0 build creates eight fonts, seven outlines and the reusable canvas. The table separates bytes allocated while building the cache from bytes that remain live afterward.

| Per cache | [v0.3.0](micro-before.txt) | [v0.4.0](micro.txt) | Change |
| --- | ---: | ---: | ---: |
| Construction time | 39.67 µs | 19.58 µs | -50.6% |
| Bytes allocated | 76,317.5 | 44,025 | -42.3% |
| Allocations | 674 | 372 | -44.8% |
| Retained heap | 70.8 KiB | 40.3 KiB | -43.1% |

To estimate retained memory, a separate test in each temporary checkout allocated space for 256 sets of references. It forced garbage collection, sampled `runtime.MemStats.HeapAlloc`, built 256 caches, then repeated the collection and measurement while keeping the caches live. The figures below divide the change in heap bytes by 256. The summary uses the median of the three samples.

| Retained bytes per cache | Sample 1 | Sample 2 | Sample 3 |
| --- | ---: | ---: | ---: |
| v0.3.0 | 72,542.53 | 72,487.94 | 72,467.03 |
| v0.4.0 | 41,280.81 | 41,226.72 | 41,226.09 |

## Offscreen rendering

Cache construction and rendering times use medians of six 500 ms samples per build. The table reports microseconds per operation. One gameplay replay covers 120 steps, including a full repaint and subsequent incremental updates. Its median fell 1.1%, within the variation between samples.

| Workload | [v0.3.0](micro-before.txt) | [v0.4.0](micro.txt) | Change |
| --- | ---: | ---: | ---: |
| Empty field | 46.725 | 47.199 | +1.0% |
| 16-row stack | 96.032 | 95.909 | -0.1% |
| Four-row clear | 87.391 | 87.721 | +0.4% |
| One horizontal move | 3.761 | 3.743 | -0.5% |
| 120-step gameplay replay | 242.190 | 239.572 | -1.1% |
| Score panel | 3.554 | 3.406 | -4.2% |
| Switch to sunset | 566.568 | 566.277 | -0.1% |
| Switch to moonlight | 567.240 | 565.917 | -0.2% |
| Switch to northern lights | 830.527 | 830.634 | +0.01% |
| Switch to sunrise | 575.708 | 575.109 | -0.1% |
| Switch to arcade glitch | 857.288 | 889.278 | +3.7% |

The first six workloads had zero allocations in every sample. Switching to the glitch scene still allocated 32 bytes in two allocations per transition. The other backgrounds each allocated 16 bytes in one allocation. Drawing individual glitch tiles added no allocations.

## Stress test

Each build forced a redraw at every step of a simulated hour. The table shows the mean of 12 batch means and the highest batch p99. Each batch covered 18,000 frames.

| Measurement | [v0.3.0](before.txt) | [v0.4.0](after.txt) |
| --- | ---: | ---: |
| Mean redraw | 65.38 µs | 65.85 µs |
| Highest batch p99 | 104.5 µs | 104.6 µs |
| Longest redraw | 2.5895 ms | 0.5197 ms |
| Redraws over 16.67 ms | 0 | 0 |
| Live heap after warm-up | 4,023,656 B | 3,992,064 B |
| Live heap at the end | 4,032,200 B | 3,994,712 B |
| Total allocated during the run | 42,248 B | 35,376 B |
| Collections | 12 | 12 |

All 216,000 redraws in each run finished within the 60 Hz budget. The upgraded build used 31,592 fewer live heap bytes after warm-up. These figures cover the whole Go process, include run-to-run variation and exclude GPU memory. The harness requested all 12 collections in each run.

## Frame pacing

Each arrow compares v0.3.0 with v0.4.0. Intervals measure time between the starts of consecutive updates. Game work covers the replay, update and canvas drawing. The replay stays on the same background throughout, so it does not exercise the glitch transition.

| Mode | Mean interval (ms) | p99 interval (ms) | Longest interval (ms) | p99 game work (ms) | Intervals over 25 ms |
| --- | ---: | ---: | ---: | ---: | ---: |
| Offscreen 60 Hz | 16.6667 → 16.6667 | 17.6202 → 17.6132 | 18.8381 → 24.9756 | 0.1397 → 0.4021 | 0 → 0 |
| Windowed uncapped | 4.1674 → 4.1754 | 4.3511 → 5.4723 | 15.5043 → 24.0969 | 0.0825 → 0.2066 | 0 → 0 |
| Windowed 60 Hz | 16.6667 → 16.6665 | 17.6181 → 17.6526 | 17.6977 → 18.2642 | 0.2145 → 0.4045 | 0 → 0 |

After 240 warm-up steps, both capped windows averaged 60.00 updates per second and redrew 330 times over 1,200 intervals. The other modes each recorded 990 redraws over 3,600 intervals. No interval exceeded 25 ms.

The upgraded build recorded higher p99 game work in all three modes. In the capped window it rose by 0.190 ms while the p99 interval rose by 0.035 ms. One run per mode cannot establish the cause. These measurements do not capture input-to-display latency.

### Follow-up on p99 game work

**Keep the current renderer.** The follow-up found no consistent increase in p99 game work attributable to v0.4.0. The original capped result of 0.4045 ms used 2.4% of the 16.67 ms frame budget. The two uninterrupted repeats of the upgraded build measured 0.1257 and 0.1295 ms. An [earlier v0.3.0 run](../graphics-v0.3.0/native-2.txt) reached 0.5483 ms.

The table shows the 99th percentile of game work in microseconds per update. The middle row isolates the dependency upgrade by running the previous renderer with v0.4.0.

| Gotris build | Continuous offscreen | Offscreen 60 Hz | Windowed 60 Hz, run 1 | Windowed 60 Hz, run 2 |
| --- | ---: | ---: | ---: | ---: |
| v0.3.0 (`5fdca33`) | 37.333 | 134.500 | 319.125 | 70.084 |
| v0.4.0 with the `5fdca33` renderer | 36.834 | 134.084 | 82.833 | 76.250 |
| v0.4.0 with `DrawCanvas` (`9b658ec`) | 37.125 | 129.500 | 125.666 | 129.458 |

The offscreen tests ran all three versions of the [same replay](../../../cmd/gotris/performance_test.go) in one process. Each build had its own canvas and game state. The harness timed each build separately and changed the execution order after each 120-step cycle, using all six orders equally. After 240 warm-up steps, it measured 72,000 updates per build continuously and 3,600 per build on a shared 60 Hz clock.

Each focused windowed run measured 1,200 updates. Taking the slowest 1% from each run yielded 72 updates. **Two replay steps accounted for 69 of those 72 updates.** The full repaint at step 0 accounted for 53 and the four-row collapse at step 80 for 16. The longest game update took 0.866 ms. The replay stays on sunset, so it never calls `DrawCanvas` for glitch tiles. The [glitch transition benchmark](#offscreen-rendering) measures that cost separately.

One additional v0.4.0 windowed run had a 5.732 s gap between updates. macOS recorded 5.730 s of lost focus, so the table excludes that run and includes its replacement. The uncapped follow-up and shorter retry timed out, leaving the original uncapped result inconclusive. The cause of the variation between runs remains uncertain.

## Reproduction

Both builds ran on December 18, 2026 on an Apple M4 Max with macOS arm64, Go 1.27.5 and a 900 × 612 canvas. The [baseline](before.txt) used clean commit `5fdca33`. The [upgraded run](after.txt) used that commit with the dependency, renderer and benchmark changes applied locally. This accounts for the `-dirty` suffix. The comparison measures the combined effect of the library upgrade and renderer changes.

Run `make bench-all` once per version and keep the windows focused. Then run `make bench-compare` for the [comparison of the two full runs](comparison.txt). Each full run includes a single sample for each Go benchmark, followed by the stress and pacing tests.

For the repeated offscreen timings, build a separate test binary in each checkout and run each once per round for six rounds. Alternate which version goes first. The commands below build and sample one version.

```sh
go test -c -o /tmp/gotris.test ./cmd/gotris
/tmp/gotris.test -test.run '^$' -test.bench '^Benchmark(SpriteCache|Draw|DrawScore|Move|Gameplay|SkyChange)$' -test.benchtime=500ms -test.benchmem
```
