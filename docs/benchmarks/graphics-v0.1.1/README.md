# Turbo Graphics v0.1.1 benchmark comparison

All 25 offscreen samples recorded zero heap allocations after the upgrade. The 120-step replay dropped from 2,828 allocations to zero and took 3.9% less time than the saved baseline. All 212 frame hashes matched across versions.

## Results

The table compares medians of five one-second samples from the [v0.1.0 baseline](../refactor/micro.txt) and the [v0.1.1 run](micro.txt). Both used Go 1.27.5 on an Apple M4 Max running macOS arm64. The benchmarks exclude setup, window presentation and GPU uploads.

| Operation | v0.1.0 | v0.1.1 | Bytes/op before → after | Allocs/op before → after |
| --- | ---: | ---: | ---: | ---: |
| Empty field | 45.811 µs | 45.542 µs | 1,440 → 0 | 144 → 0 |
| 16-row stack | 101.877 µs | 95.881 µs | 10,080 → 0 | 1,008 → 0 |
| Four-row clear animation | 91.742 µs | 86.586 µs | 9,280 → 0 | 928 → 0 |
| Score panel | 11.885 µs | 13.473 µs | 60 → 0 | 6 → 0 |
| 120-step replay | 289.009 µs | 277.764 µs | 28,280 → 0 | 2,828 → 0 |

The score panel had a higher median after the upgrade. A follow-up ran five pairs of 500 ms samples, alternating which version ran first. Times ranged from 14.408 to 19.325 µs with [v0.1.0](score-before.txt) and 14.008 to 31.695 µs with [v0.1.1](score.txt). That variability makes the timing change inconclusive. Allocations fell from six to zero in every pair.

## Repeat the offscreen benchmarks

```sh
go test -run '^$' -bench 'Draw|Gameplay' -benchmem -benchtime=1s -count=5 ./cmd/gotris
```

## Simulated hour and native frame pacing

On December 17, 2026, we ran the [standard stress and window tests](../README.md#repeat-the-measurements) sequentially on the same machine. The saved baseline is [the last refactor](../refactor/README.md). For fresh comparisons, both binaries used Gotris `806010b` and Go 1.27.5. The v0.1.0 build used the module files from `e34316a` via `-modfile`. We verified each binary's graphics version with `go version -m`.

### Forced redraws

Each run forced 216,000 offscreen redraws as fast as possible after 1,200 warm-up steps. This represents one hour at 60 Hz in about 14–15 seconds of measured work. The harness collected 12 equal batches and forced a garbage collection after each, outside frame timing.

| Metric | [Saved v0.1.0](../refactor/soak.txt) | [Fresh v0.1.0](soak-before.txt) | [v0.1.1](soak.txt) | [v0.1.1 repeat](soak-repeat.txt) |
| --- | ---: | ---: | ---: | ---: |
| Mean work per frame | 68.13 µs | 71.28 µs | 65.21 µs | 68.61 µs |
| First → last batch median (µs) | 70.3 → 70.3 | 71.4 → 71.2 | 68.3 → 68.2 | 67.9 → 67.9 |
| Highest batch p99 | 112.9 µs | 218.5 µs | 196.8 µs | 198.0 µs |
| Longest frame | 2.613 ms | 2.630 ms | 1.896 ms | 7.546 ms |
| Frames over 16.67 ms | 0 | 0 | 0 | 0 |
| Cumulative Go bytes allocated | 1,039,697,232 | 1,039,701,832 | 40,952 | 34,512 |
| Collections beyond the 12 forced samples | 253 | 253 | 0 | 0 |
| Change in live heap after collection | +17,512 B | +22,864 B | +8,544 B | +2,648 B |

Both v0.1.1 runs allocated over 99.99% fewer bytes than the saved baseline, including harness overhead. The live heap stayed within a 320-byte range after the first batch in each run. All runs held at one goroutine. Mean work fell 4.3% on the first run and rose 0.7% on the repeat versus the saved baseline. The worst batch p99 increased versus the saved run on both versions. The timing differences are less consistent than the allocation reduction.

### Native window

The capped test measured 1,200 updates over 20 seconds with 330 redraws. The uncapped test measured 3,600 updates with 990 redraws. Both excluded 240 warm-up updates. Intervals measure the time between update starts. Work includes game updates and canvas drawing, excluding waits and presentation. These tests do not measure physical display timing.

| Window run | Mean FPS | p99 interval | Longest interval | p99 work | Total Go allocations |
| --- | ---: | ---: | ---: | ---: | ---: |
| [Capped, saved v0.1.0](../refactor/native.txt) | 60.00 | 17.627 ms | 20.674 ms | 0.391 ms | 36.48 MB |
| [Capped, fresh v0.1.0](native-before.txt) | 60.00 | 17.625 ms | 17.903 ms | 0.312 ms | 36.45 MB |
| [Capped, v0.1.1](native.txt) | 60.00 | 17.607 ms | 17.660 ms | 0.299 ms | 36.22 MB |
| [Uncapped, saved v0.1.0](../refactor/uncapped.txt) | 230.99 | 8.846 ms | 10.789 ms | 0.140 ms | 109.74 MB |
| [Uncapped, saved v0.1.0 repeat](../refactor/uncapped-repeat.txt) | 143.86 | 7.600 ms | 15.067 ms | 0.285 ms | 109.75 MB |
| [Uncapped, fresh v0.1.0](uncapped-before.txt) | 240.03 | 4.658 ms | 5.879 ms | 0.189 ms | 109.80 MB |
| [Uncapped, v0.1.1](uncapped.txt) | 239.84 | 4.566 ms | 12.736 ms | 0.185 ms | 108.98 MB |
| [Uncapped, v0.1.1 repeat](uncapped-repeat.txt) | 239.63 | 5.300 ms | 8.497 ms | 0.154 ms | 109.11 MB |

The capped v0.1.1 window averaged 16.6667 ms between updates. Of 1,200 intervals, 591 exceeded the exact 1/60 second target and none exceeded 25 ms. Cumulative Go allocations fell 0.7% versus the saved capped run, with seven collections in both. The live heap grew by 3,536 bytes on v0.1.1. All native runs held at four goroutines.

Fresh uncapped runs differed by less than 0.2% in throughput. The first v0.1.1 run started with 8.40 MB of live heap after warm-up. The repeat started with 6.17 MB, close to the fresh v0.1.0 run's 6.18 MB. These short windows cannot establish long-term native or GPU memory stability.
