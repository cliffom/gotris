# Turbo Graphics v0.5.0 upgrade

**Gameplay performance held steady.** Median time for the 120-step replay fell by 0.2%, and all 25 Go benchmarks kept the same allocation counts per operation. Both versions matched all [216 reference frames](../../../cmd/gotris/testdata/render_hashes.txt).

[Turbo Graphics v0.5.0](https://github.com/cliffom/turbo-go/compare/graphics/v0.4.1...graphics/v0.5.0) adds `MustNewSprite` for built-in artwork defined by text rows and a palette. Gotris still draws its fonts and ghost outlines on reusable canvases, fills six rectangles per solid block and uses `DrawCanvas` for glitch lettering. Only the dependency version and checksums changed for this comparison.

## Offscreen rendering

Times are medians of six 300 ms samples per build in microseconds per operation. Each gameplay replay covers two seconds of simulated play. The sample ranges overlapped for every workload.

| Workload | [v0.4.1](micro-before.txt) | [v0.5.0](micro-after.txt) |
| --- | ---: | ---: |
| Build sprite cache | 17.636 | 17.417 |
| Empty field | 36.223 | 36.453 |
| 16-row stack | 61.726 | 61.859 |
| Four-row clear | 58.416 | 58.544 |
| Move piece and ghost | 2.941 | 2.942 |
| Gameplay replay | 180.959 | 180.667 |
| Score labels | 2.976 | 2.962 |
| Sunset | 381.730 | 382.822 |
| Moonlight | 383.479 | 385.854 |
| Aurora | 542.415 | 544.159 |
| Sunrise | 387.744 | 388.555 |
| Arcade glitch | 685.496 | 693.822 |

The [single full-suite comparison](comparison.txt) showed a 21.5% reduction in sprite cache construction time. The difference shrank to 1.2% in the repeated measurements. Both builds used 352 allocations per cache build, so the results give little reason to expect a startup speedup.

Field draws, moves, replays and score labels remained allocation-free. Each background change allocated 16 bytes once, except arcade glitch, which allocated 32 bytes in two allocations.

## Stress test

Each run forced 216,000 redraws in 12 equal batches, equivalent to one simulated hour. Both runs stayed within the 16.67 ms frame budget on every redraw.

| Metric | v0.4.1 | v0.5.0 |
| --- | ---: | ---: |
| Mean redraw (µs) | 47.775 | 46.583 |
| Longest redraw (ms) | 2.7895 | 0.3584 |
| Redraws over 16.67 ms | 0 | 0 |
| Final live Go heap (bytes) | 3,999,952 | 3,994,936 |
| Bytes allocated after warm-up | 35,488 | 35,376 |

The harness requested one garbage collection after each timed batch. Both runs recorded 12 collections. The memory counters cover the Go process and exclude GPU memory.

## Frame pacing

Each pair shows v0.4.1 → v0.5.0 in milliseconds. Intervals measure the time between update starts. Game work includes the replay, update and canvas drawing. These measurements do not capture input-to-display latency.

| Replay | Intervals | Mean interval | p99 interval | Longest interval | p99 game work |
| --- | ---: | ---: | ---: | ---: | ---: |
| Offscreen, 60 Hz | 3,600 | 16.6665 → 16.6667 | 17.5986 → 17.6193 | 17.6757 → 18.6933 | 0.1066 → 0.1280 |
| Windowed, uncapped | 3,600 | 4.1759 → 4.1731 | 5.4543 → 5.4822 | 13.1845 → 9.2747 | 0.1334 → 0.1596 |
| Windowed, 60 Hz | 1,200 | 16.6670 → 16.6666 | 17.6121 → 17.6280 | 18.8629 → 17.7080 | 0.3019 → 0.3282 |

The p99 game work rose by 21–27 µs across the three replays. In the 60 Hz window, the new p99 was 0.3282 ms, about 2% of the frame budget. Neither build recorded an interval over 25 ms. With one run per mode per build, the measurements cannot establish a change in tail latency caused by the upgrade.

### Follow-up on p99 game work

**Keep v0.5.0 and the current renderer.** The follow-up found no consistent regression. In the 60 Hz window, the original 26.3 µs increase fell to less than 1 µs across the repeated runs. The v0.5.0 p99 used about 0.7% of the 16.67 ms frame budget.

Each version ran the [same replay](../../../cmd/gotris/performance_test.go) twice per mode, reversing the order in the second round. A temporary test build saved each update's work time and interval after the replay finished. All p99 values below are in microseconds. The pooled columns use all individual updates from both runs of each version.

| Replay | Updates per run | v0.4.1 runs | v0.5.0 runs | v0.4.1 pooled | v0.5.0 pooled |
| --- | ---: | ---: | ---: | ---: | ---: |
| Offscreen, 60 Hz | 1,800 | 113.0, 248.5 | 110.2, 109.1 | 142.6 | 109.1 |
| Windowed, uncapped | 3,600 | 115.5, 104.0 | 109.1, 111.3 | 107.8 | 111.1 |
| Windowed, 60 Hz | 1,200 | 260.0, 92.4 | 218.6, 109.8 | 115.6 | 116.5 |

In the 60 Hz window, v0.5.0 had the lower p99 in the first round and v0.4.1 in the second. Neither version recorded an interval over 25 ms in this mode.

Two steps in the 120-step replay accounted for **45 of the 48 slowest updates** across the four windowed 60 Hz runs. Taking the slowest 1% from each run yielded 12 updates per run. The full foreground repaint at step 0 accounted for 32 updates and the four-row collapse at step 80 for 13.

The game and benchmark binaries compiled for each version had identical machine code after excluding the Go build ID from the macOS `__text` section. The variation between runs was larger than the pooled difference in the 60 Hz window. The original timing difference remains unexplained.

One uncapped v0.4.1 run had an 8.087 s gap between updates. The preceding update took only 1.2 µs of game work. The table excludes that interrupted run and includes its replacement, whose longest interval was 28.83 ms. The cause of the interruption is unknown.

## Reproduction

Measured December 19, 2026 UTC on an Apple M4 Max running macOS arm64 with Go 1.27.5 and a 900 × 612 canvas.

1. Run `go test -count=1 ./...` and `make bench-all` on clean commit `d57c2fb` for the [v0.4.1 baseline](before.txt).
2. Update only the Turbo Graphics requirement and checksums to v0.5.0. Repeat the tests and full suite for the [v0.5.0 run](after.txt). The local module edits account for the `-dirty` suffix. Keep both benchmark windows focused during each run.
3. Run `make bench-compare` to generate the [full comparison](comparison.txt). Its Go benchmark rows use one sample per build.
4. For the repeated measurements, build a separate test binary for each version. Run each binary once per round for six rounds, reversing the order every round and starting with v0.4.1.

```sh
go test -c -o /tmp/gotris.test ./cmd/gotris
/tmp/gotris.test -test.run '^$' -test.bench '^Benchmark(SpriteCache|Draw|DrawScore|Move|Gameplay|SkyChange)$' -test.benchtime=300ms -test.benchmem
```
