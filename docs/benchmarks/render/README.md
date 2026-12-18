# Rendering comparison

Measured on December 17, 2026 using the [baseline hardware and commands](../README.md#repeat-the-measurements). The renderer now compares visible tiles and panel values with the previous game state. It uses Turbo's Pixel for small details and FillRectangle for larger regions. The library, game rules and frame limiter are unchanged.

## Allocation and time per operation

Medians of five one-second samples on the Apple M4 Max. The first three rows measure full repaints, including all dynamic panels. The replay measures 120 simulation steps with 33 draw calls, starting with a full repaint. It includes movement, rotation, a four-row clear and Hold. Each time excludes frame pacing and the native window.

| Workload | Allocations before → after | Reduction | Bytes before → after | Time before → after |
| --- | ---: | ---: | ---: | ---: |
| Empty field | 1,510 → 148 | 90.2% | 15,098 → 1,462 | 62.19 → 45.46 µs |
| 16-row stack | 3,238 → 1,012 | 68.7% | 32,389 → 10,108 | 120.90 → 101.62 µs |
| Four-row clear | 2,836 → 932 | 67.1% | 28,362 → 9,307 | 108.62 → 91.34 µs |
| 120-step replay | 68,998 → 2,851 | 95.9% | 689,965 → 28,500 | 2.754 → 0.307 ms |

The [original benchmarks](../micro.txt) covered full repaints. For the new BenchmarkGameplay, the same benchmark ran against [the renderer in 4d3b40b](gameplay-before.txt) and the [updated renderer](micro.txt). Gravity, rotation and hard drop still allocate zero bytes in the update benchmarks.

## Forced redraw stress test

The [original](../soak.txt) and [updated](soak.txt) runs each simulated 216,000 frames with a full repaint on every step. This deliberately disables reuse of unchanged tiles.

| Metric | Before | After |
| --- | ---: | ---: |
| Cumulative allocated bytes | 4,786,639,384 | 1,048,738,936 |
| Garbage collections including forced samples | 1,200 | 276 |
| Change in live Go heap after collection | +32,536 B | +8,424 B |
| Mean work per frame | 0.0870 ms | 0.0676 ms |
| Slowest frame | 6.419 ms | 1.546 ms |
| Frames over 16.67 ms | 0 | 0 |

Both runs kept one goroutine. Cumulative allocations measure memory churn. The post-collection heap samples give a separate measure of retained Go memory. One simulated hour cannot rule out slow leaks in a live window.

## Frame pacing and memory

The same inputs ran at a fixed simulation step in each pair. Work covers the update and drawing code. Cadence includes the time between updates and serves as a proxy for frame pacing. See the [measurement details](../README.md#frame-pacing) for limitations.

| Test | Total Go bytes before → after | p99 work before → after | p99 interval before → after |
| --- | ---: | ---: | ---: |
| [Paced offscreen](paced.txt), 3,600 frames | 20,701,056 → 857,640 | 0.948 → 0.404 ms | 17.610 → 17.581 ms |
| [Paced window](native.txt), 1,200 frames | 43,068,648 → 36,467,784 | 0.909 → 0.425 ms | 17.654 → 17.612 ms |
| [Uncapped window](uncapped.txt), 3,600 frames | 129,725,472 → 109,833,528 | 0.454 → 0.180 ms | 5.334 → 5.248 ms |

Both capped tests averaged 60.00 FPS with no interval over 25 ms. The longest interval in the capped window was 17.71 ms. The uncapped comparison excludes two interrupted attempts with gaps of 32.3 and 2.3 seconds.

The 20-second capped window allocated 15.3% fewer Go bytes overall. That includes the graphics backend, which still runs on every focused frame, even when the game leaves the canvas untouched. Post-collection heap grew by 3,632 bytes during this run and goroutines stayed at four.

## Visual checks

The original and updated renderers produced identical full-canvas pixel hashes for 212 frames across the replay, all seven pieces, score and message variations, and the clear animation. Run `go test -run TestIncrementalDraw` to compare incremental updates against a full repaint through the replay, pause, resume, restart and Hold.
