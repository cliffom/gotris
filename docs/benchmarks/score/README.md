# Score formatting comparison

Measured December 17, 2026 on an Apple M4 Max, macOS arm64, Go 1.27.5. The comparison starts from Gotris `8d37380`. The score, rows, level, combo and award labels now reuse a local 32-byte buffer. The game still uses Turbo Graphics v0.1.0.

## Results with the pinned library

Medians of five one-second samples. The [previous renderer benchmarks](../render/micro.txt) and [updated benchmarks](micro.txt) use the same fixtures. The [new score panel benchmark on the previous code](panel-before.txt) includes a seven-digit score, three-digit row count, combo, back-to-back indicator and T-spin award.

| Operation | Allocations before → after | Bytes before → after | Time before → after |
| --- | ---: | ---: | ---: |
| Score panel | 16 → 6 | 152 → 60 | 12.07 → 11.87 µs |
| Empty field | 148 → 144 | 1,462 → 1,440 | 45.46 → 46.64 µs |
| 16-row stack | 1,012 → 1,008 | 10,108 → 10,080 | 101.62 → 101.87 µs |
| Four-row clear | 932 → 928 | 9,307 → 9,280 | 91.34 → 91.29 µs |
| 120-step replay | 2,851 → 2,828 | 28,500 → 28,280 | 306.91 → 307.77 µs |

The score panel's six remaining allocations come from three Turbo background fills. The replay saves 23 allocations across 120 steps and 33 draw calls. Replay time was essentially unchanged.

The [allocation profile](profile.txt) covers 100 offscreen replays with every allocation sampled and the results filtered to replay stacks. All recorded bytes came from Turbo's `FillRectangle` call path, including `image.NewUniform`. Formatting no longer appears in the allocation profile.

In the [216,000-frame stress run](soak.txt), cumulative Go allocations fell from 1,048,738,936 to 1,039,695,872 bytes, about 9 MB saved. Collections fell from 276 to 265, including 12 forced checks. The post-collection heap increased by 17,064 bytes during this run versus 8,424 bytes [previously](../render/soak.txt). These small changes in retained memory are distinct from cumulative allocation volume.

The [20-second window replay](native.txt) averaged 60.00 FPS. Go allocations across the process were essentially flat at 36.45 MB versus [36.47 MB previously](../render/native.txt). The p99 update interval changed from 17.61 to 17.64 ms. Two intervals exceeded 25 ms, with a maximum of 28.85 ms. The longest measured game update and draw took 0.97 ms. The test cannot attribute the longer intervals to a particular cause. A separate attempt with a 9.34-second callback gap was excluded.

## Isolating the cost of formatting

A separate comparison used a temporary module replacement with the reusable uniform color prototype from [Turbo Go issue #216](https://github.com/cliffom/turbo-go/issues/216). This removes the library's fill allocations. The project dependency is unchanged.

| Operation | Allocations before → after | Bytes before → after |
| --- | ---: | ---: |
| Score panel with T-spin award | 10 → 0 | 88 → 0 |
| Each full repaint fixture | 4 → 0 | 21 → 0 |
| 120-step replay | 23 → 0 | 176 → 0 |

Compare the [previous panel](prototype-panel-before.txt) and [previous replay and redraws](prototype-before.txt) with the [new results](prototype.txt). The [forced-redraw run](prototype-soak.txt) allocated 34,528 bytes across the entire process during measurement, including benchmark reporting and runtime overhead, down from [8,293,880 bytes](prototype-soak-before.txt). All 12 collections were forced by the measurement harness. Zero allocations per benchmark operation applies only to these offscreen workloads.

## Verification

All 212 reference frame hashes matched. The regression test compares the cost of rendering a complete score panel with the cost of its three background fills. It covers maximum-size integer labels and runs against either library configuration.

```sh
go test -run '^TestScore(Text|FormattingAllocations)$' ./cmd/gotris
go test -run '^$' -bench 'Draw|Gameplay' -benchmem -benchtime=1s -count=5 ./cmd/gotris
```

See the [original measurement instructions](../README.md#repeat-the-measurements) for the stress and window tests.
