# Turbo Graphics v0.3.0 and procedural sprites

Building the font and ghost sprites at startup took **45.0% less time** and **74.0% fewer allocations**. The savings amount to about 32 µs once per launch. The gameplay replay stayed allocation-free and its median time rose 0.9%, within the variation between samples.

Gotris draws glyphs with `Pixel` and ghost outlines with `Rectangle`. Each builder reuses a small canvas, calls `ClearTransparent` before drawing and captures each image with `Sprite`. The game still draws the same cached sprites at runtime. Solid blocks, previews and clear animations keep their existing drawing code.

Both versions matched all [216 reference frames](../../../cmd/gotris/testdata/render_hashes.txt). The upgraded build also passed the incremental rendering test without changing any expected hashes.

## Sprite cache construction

One [BenchmarkSpriteCache](../../../cmd/gotris/benchmark_test.go) operation builds the 12 fonts and seven ghost outlines. The measurements cover this part of startup only. The tables use medians of five 500 ms samples per build.

| Per cache | [v0.2.1](micro-before.txt) | [v0.3.0](micro.txt) | Change |
| --- | ---: | ---: | ---: |
| Construction time | 70.487 µs | 38.743 µs | -45.0% |
| Bytes allocated | 83,122 | 76,317 | -8.2% |
| Allocations | 2,592 | 674 | -74.0% |

The retained cache stayed at **70.8 KiB** in both builds. The new code avoids the temporary strings used to describe the sprite rows. The saved sprites have the same pixel dimensions and colors.

A separate heap probe used the [v0.2.1 cache experiment](../graphics-v0.2.1/README.md#sprite-cache-follow-up) method. It allocated storage for 256 sets of references, forced garbage collection, built all 256 caches and forced collection again while keeping them live. Each sample below divides the change in `runtime.MemStats.HeapAlloc` by 256.

| Retained bytes per cache | Sample 1 | Sample 2 | Sample 3 |
| --- | ---: | ---: | ---: |
| v0.2.1 | 72,539.97 | 72,509.78 | 72,444.75 |
| v0.3.0 | 72,607.44 | 72,444.38 | 72,488.38 |

## Offscreen rendering

Times are microseconds per operation. The 120-step replay covers two seconds of simulated gameplay, including a full repaint, incremental redraws and idle steps. Individual replay samples ranged from 233 to 266 µs before and 233 to 267 µs after the upgrade.

| Workload | [v0.2.1](micro-before.txt) | [v0.3.0](micro.txt) | Change |
| --- | ---: | ---: | ---: |
| Empty field | 46.058 | 46.704 | +1.4% |
| 16-row stack | 93.455 | 94.374 | +1.0% |
| Four-row clear | 86.055 | 86.070 | +0.02% |
| One horizontal move | 3.722 | 3.692 | -0.8% |
| 120-step gameplay replay | 260.709 | 263.118 | +0.9% |
| Score panel | 3.509 | 3.484 | -0.7% |
| Switch to sunset | 565.922 | 559.670 | -1.1% |
| Switch to moonlight | 557.096 | 559.491 | +0.4% |
| Switch to northern lights | 814.527 | 817.383 | +0.4% |
| Switch to sunrise | 566.838 | 570.965 | +0.7% |
| Switch to arcade glitch | 841.028 | 844.774 | +0.4% |

Every sample of the first six workloads recorded zero heap allocations. Each scenery change allocated 16 bytes in one allocation, except arcade glitch at 32 bytes in two allocations. These counts matched across builds.

## Stress test

Each build simulated one hour of gameplay in 12 batches of 18,000 forced redraws. The mean uses the 12 batch means. The highest batch p99 is the largest 99th percentile across the batches.

| Measurement | [v0.2.1](before.txt) | [v0.3.0](after.txt) |
| --- | ---: | ---: |
| Mean redraw | 65.11 µs | 66.56 µs |
| Highest batch p99 | 110.7 µs | 117.6 µs |
| Longest redraw | 1.0508 ms | 2.5221 ms |
| Redraws over 16.67 ms | 0 | 0 |
| Live heap after warm-up | 4,029,472 B | 4,029,216 B |
| Live heap at the end | 4,032,568 B | 4,037,776 B |
| Total allocated during the run | 35,936 B | 40,104 B |
| Collections | 12 | 12 |

The upgraded run averaged 2.2% more time per redraw. All 216,000 redraws in each run finished within the 60 Hz budget. The harness forced all 12 garbage collections in each run. The heap numbers cover the whole Go process after warm-up and exclude GPU memory.

## Frame pacing

Each arrow compares v0.2.1 with v0.3.0. Intervals measure time between the starts of consecutive updates. Game work covers the update and any canvas drawing. These measurements exclude input-to-display latency.

| Mode | Mean interval (ms) | p99 interval (ms) | Longest interval (ms) | p99 game work (ms) | Intervals over 25 ms |
| --- | ---: | ---: | ---: | ---: | ---: |
| Offscreen 60 Hz | 16.6666 → 16.6667 | 17.6442 → 17.7106 | 23.8521 → 23.7471 | 0.0852 → 0.1235 | 0 → 0 |
| Windowed uncapped | 4.1685 → 4.1999 | 4.8161 → 6.2214 | 11.6815 → 17.7833 | 0.0779 → 0.0915 | 0 → 0 |
| Windowed 60 Hz | 16.6667 → 17.7765 | 17.6550 → 17.9741 | 17.7891 → 1347.0821 | 0.0870 → 0.0978 | 0 → 1 |

The capped window recorded 1,200 intervals after 240 warm-up steps. The other modes recorded 3,600 each. Both builds redrew 330 and 990 times respectively. The uncapped p99 interval rose by 1.41 ms. A single run per build cannot establish the cause.

### Focus loss during the 60 Hz windowed run

**Focus loss almost certainly explains the 1.347 s gap.** The macOS log for `gotris.test` recorded `ApplicationWillResignActive` at 13:10:49.058 and `ApplicationDidBecomeActive` at 13:10:50.403 PST on December 18, 2026. The application was inactive for 1,345 ms, within 2.1 ms of the [recorded interval](after.txt) of 1,347.0821 ms. The longest game update took 0.1737 ms.

Turbo Graphics pauses animation callbacks while the window lacks focus. This behavior was unchanged from v0.2.1. The [benchmark](../../../cmd/gotris/performance_test.go) measures elapsed time between updates, so the first interval after focus returns includes the pause. During play, [Gotris](../../../cmd/gotris/main.go) caps the elapsed time applied to a single update at 100 ms.

An isolated 60-interval replay reproduced the gap. Simulating 1,345 ms without focus produced one 1,345.813 ms interval. In the original run, the 1,199 intervals outside the interruption averaged approximately 16.668 ms. The table above and [comparison](comparison.txt) retain the full run, including the interruption.

For a representative 60 Hz comparison, use the two uninterrupted `GOTRIS_PERF=native` repeats below. Both averaged 60.00 updates per second. These results support keeping the game loop unchanged.

| v0.3.0 repeat | Mean interval | p99 interval | Longest interval | Intervals over 25 ms |
| --- | ---: | ---: | ---: | ---: |
| [First](native-1.txt) | 16.6667 ms | 17.7815 ms | 20.4187 ms | 0 |
| [Second](native-2.txt) | 16.6666 ms | 17.8182 ms | 19.5560 ms | 0 |

## Reproduction

The tests ran on December 18, 2026 on an Apple M4 Max with macOS arm64, Go 1.27.5 and a 900 × 612 canvas. The [baseline](before.txt) used clean commit `fb0e7bc`. The [upgraded run](after.txt) used that commit with Turbo Graphics v0.3.0, procedural sprites and the cache benchmark applied locally, hence the `-dirty` suffix.

Run `make bench-all` once per build with each game window focused. Run `make bench-compare` to generate the [single-run comparison](comparison.txt). It lists `SpriteCache` as added because the original suite did not include it.

For the repeated samples, copy the updated [benchmark_test.go](../../../cmd/gotris/benchmark_test.go) into a temporary checkout of the baseline. In its `draw.go`, name the existing anonymous ghost initializer `newGhostSprites` and call it from `var ghostSprites = newGhostSprites()`. Keep the original string-based implementation. Build a separate test binary for each version. Run each binary once per round for five rounds, alternating which goes first.

```sh
go test -c -o /tmp/gotris.test ./cmd/gotris
/tmp/gotris.test -test.run '^$' -test.bench '^Benchmark(SpriteCache|Draw|DrawScore|Move|Gameplay|SkyChange)$' -test.benchtime=500ms -test.benchmem
```
