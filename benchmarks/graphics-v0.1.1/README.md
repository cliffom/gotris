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
go test -run '^$' -bench 'Draw|Gameplay' -benchmem -benchtime=1s -count=5
```
