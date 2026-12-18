# Turbo Graphics v0.2.1 and sprites

The 120-step gameplay replay took **20.3% less time per run** in the offscreen benchmark. The score panel took 64.6% less time and a horizontal move took 19.8% less. All three stayed at zero heap allocations per operation. The sprite build used about 78 KiB more live heap after warm-up.

## What changed

Gotris now builds the 5×7 font and the seven ghost outlines once at startup with Turbo Graphics v0.2.1. Text reuses the same glyphs at different scales. Each ghost tile draws an 11×11 outline at 2× scale, leaving the center transparent. Solid blocks, the preview queue and the clear animation still use the original drawing primitives.

Both builds matched all [216 reference frames](../../../cmd/gotris/testdata/render_hashes.txt) without regenerating the hashes. The comparison covers the library upgrade and the renderer changes together.

## Offscreen drawing

Times are medians of five 500 ms samples per build, in microseconds per operation. Negative changes mean less time. The first six workloads recorded zero bytes and zero allocations per operation in every sample. Changing the sky still allocated 16 bytes in one allocation, or 32 bytes in two allocations for the glitch scene.

| Workload | [v0.1.2](micro-before.txt) | [v0.2.1 with sprites](micro.txt) | Change |
| --- | ---: | ---: | ---: |
| Empty field | 53.615 | 46.673 | -12.9% |
| 16-row stack | 103.309 | 95.637 | -7.4% |
| Four-row clear | 92.897 | 87.101 | -6.2% |
| Score panel | 9.887 | 3.500 | -64.6% |
| One horizontal move | 4.674 | 3.748 | -19.8% |
| 120-step gameplay replay | 300.708 | 239.602 | -20.3% |
| Switch to sunset | 592.585 | 572.987 | -3.3% |
| Switch to moonlight | 586.319 | 562.641 | -4.0% |
| Switch to northern lights | 860.732 | 819.452 | -4.8% |
| Switch to sunrise | 604.957 | 571.945 | -5.5% |
| Switch to arcade glitch | 965.859 | 847.550 | -12.2% |

`BenchmarkMove` shifts a vertical I across the edge of the well and back, one move per operation. Each move updates both the active piece and all four ghost tiles. The gameplay replay includes a full repaint, incremental redraws and idle updates. Its time is the work to simulate two seconds of play without waiting for the display.

## Forced redraws and memory

The stress test simulates one hour in 216,000 frames. Each build ran once, with 12 batches of 18,000 forced redraws. The mean uses the reported batch means. The p99 row shows the highest batch p99.

| Measurement | [v0.1.2](before.txt) | [v0.2.1 with sprites](after.txt) |
| --- | ---: | ---: |
| Mean work per frame | 72.39 µs | 65.49 µs |
| Highest batch p99 | 117.1 µs | 104.0 µs |
| Longest frame | 0.725 ms | 1.625 ms |
| Frames over 16.67 ms | 0 | 0 |
| Live heap after warm-up | 3,950,808 B | 4,030,304 B |
| Live heap at the end | 3,959,368 B | 4,033,384 B |
| Cumulative allocation during the run | 41,832 B | 36,352 B |

Mean redraw time fell 9.5%. The longest individual frame took more time in the sprite run. Both builds stayed within the 60 Hz budget on every forced redraw.

The sprite build started the measured portion with 77.6 KiB more live Go heap after collection. This difference includes the cached sprites and run-to-run variation. It excludes GPU memory. During the run, live heap grew by 3,080 B with sprites and 8,560 B before. Both recorded only the 12 collections requested by the harness.

### Sprite cache follow-up

**Keep the startup cache.** It retained about 70.8 KiB, or 1.8% of the sprite build’s live Go heap after warm-up. The main fonts and labels accounted for 35.4 KiB, the six glitch colors for 31.5 KiB and the ghost outlines for 3.8 KiB. The 77.6 KiB figure above measures the difference between two whole game runs. This follow-up measured the cache separately.

| Strategy | At startup | After the first glitch scene |
| --- | ---: | ---: |
| Current cache | 70.8 KiB | 70.8 KiB |
| Compact font tables | 61.4 KiB | 61.4 KiB |
| Load glitch fonts on demand | 35.5 KiB | 71.9 KiB |
| Both changes | 30.8 KiB | 61.8 KiB |

Compact tables replaced each font’s 128 ASCII slots with a shared character index and 40 slots per font. Timings showed no consistent slowdown, but saving 9.4 KiB did not justify the extra lookup and indexing code.

Loading glitch fonts on demand saved about 35 KiB until level 13 or an earlier manual switch. Building them then took about 39 µs and 1,376 allocations. This prototype kept a separate dark font for the glitch tiles, so its fully loaded cache was slightly larger. The current implementation shares that font with the title and does all sprite construction before play.

All four builds matched the 216 reference frames and recorded zero allocations for movement, score drawing and the gameplay replay. Revisit the cache if the artwork or palette grows substantially.

The [cache measurements and timing samples](sprite-cache.txt) came from temporary copies of `4f302f0`. For each memory estimate, the test retained 256 copies, forced garbage collection before and after construction, and divided the change in Go heap bytes by 256. Deferred totals add the separately measured startup and glitch sets. The offscreen benchmarks used five 275 ms samples per build and seven additional 600 ms gameplay samples. These timings cannot rule out small performance differences.

## Frame pacing

Each replay discards 240 warm-up steps. The offscreen and uncapped windowed modes then measure 3,600 intervals each. The capped window measures 1,200. Redraw counts matched across builds in all three modes.

| Mode | Mean interval (ms) | p99 interval (ms) | Longest interval (ms) | p99 game work (ms) |
| --- | ---: | ---: | ---: | ---: |
| Offscreen 60 Hz | 16.6667 → 16.6665 | 17.6257 → 18.8308 | 21.8792 → 24.2563 | 0.1517 → 0.3834 |
| Windowed uncapped | 4.1926 → 4.1822 | 6.5576 → 5.2046 | 12.9163 → 15.4859 | 0.1610 → 0.1316 |
| Windowed 60 Hz | 16.6665 → 16.6659 | 17.7360 → 17.5589 | 21.0033 → 19.1743 | 0.3912 → 0.1304 |

Each arrow runs from v0.1.2 to v0.2.1 with sprites. Both capped windows averaged 60.00 updates per second. None of the six replays had an interval above 25 ms. The offscreen p99 interval increased while both windowed p99 intervals fell. One run per mode is too little to attribute that variation to sprites. The replay measures time between updates and work inside the game loop. It does not measure input-to-display latency.

## Reproduction

Measurements used an Apple M4 Max, macOS arm64, Go 1.27.5 and a 900 × 612 canvas on December 18, 2026. Run `make bench-all` with each window focused. The [first run](before.txt) used clean Gotris commit `d95ba62` with Turbo Graphics v0.1.2. The [second run](after.txt) used that commit with the v0.2.1 upgrade, sprite renderer and new movement benchmark applied locally, hence the `-dirty` suffix. The reports contain one sample per Go benchmark plus all stress and pacing results.

The [output from make bench-compare](comparison.txt) compares the two single runs. It lists `Move` as added because the original suite did not include that benchmark. The table above uses separate repeated samples with identical benchmark code on both sides.

For the repeated offscreen measurements, copy the updated [benchmark_test.go](../../../cmd/gotris/benchmark_test.go) into a temporary checkout of the baseline to include `BenchmarkMove`. Build a test binary in each checkout, then run each binary once per round for five rounds, alternating which goes first. The following commands show one build and sample.

```sh
go test -c -o /tmp/gotris.test ./cmd/gotris
/tmp/gotris.test -test.run '^$' -test.bench '^Benchmark(Draw|DrawScore|Move|Gameplay|SkyChange)$' -test.benchtime=500ms -test.benchmem
```
