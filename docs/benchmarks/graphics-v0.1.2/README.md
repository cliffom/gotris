# Turbo Graphics v0.1.2 benchmark comparison

Turbo Graphics v0.1.2 [skips texture uploads on untouched frames](https://github.com/cliffom/turbo-go/pull/220). In the capped replay, Gotris held 60 FPS and allocated 12.2% fewer Go heap bytes. Both releases matched all [212 reference frames](../../../cmd/gotris/testdata/render_hashes.txt).

Measured December 17, 2026 on an Apple M4 Max, macOS arm64, Go 1.27.5. Both native binaries used Gotris `25d4296` with the published graphics modules. The [standard benchmark commands](../README.md#repeat-the-measurements) use a 900 × 612 canvas.

## Capped native window

One run per release, v0.1.1 first. Both measured 1,200 updates after 240 warm-up steps, with 330 redraw requests each.

| Metric | [v0.1.1](native-before.txt) | [v0.1.2](native.txt) |
| --- | ---: | ---: |
| Mean FPS | 60.00 | 60.00 |
| p99 update interval | 17.634 ms | 17.529 ms |
| Longest interval | 17.664 ms | 17.658 ms |
| Intervals over 25 ms | 0 | 0 |
| Cumulative Go bytes allocated | 36,151,520 | 31,734,008 |
| Automatic garbage collections | 6 | 5 |
| Change in live heap after collection | +4,208 B | +4,464 B |

The collection counts exclude the final forced sample. These 20-second runs measure update cadence and Go memory. Small timing differences and long-term GPU memory behavior need more data.

In a separate headless check, a temporary test called v0.1.2's `syncFrame` after each update and copied uploaded bytes into a retained buffer. The buffer matched the canvas at every step. Of 1,200 measured steps, 280 requested uploads. The other 50 redraw requests advanced the line-clear timer with unchanged visible tiles. This check counts upload decisions independently of the native timing runs.

## Offscreen rendering

Medians of five one-second samples. All five workloads allocated zero bytes per operation on both versions. These runs use the saved v0.1.1 baseline, so timing differences include variation between sessions, especially for the score panel.

| Operation | [Saved v0.1.1](../graphics-v0.1.1/micro.txt) | [v0.1.2](micro.txt) |
| --- | ---: | ---: |
| Empty field | 45.542 µs | 41.719 µs |
| 16-row stack | 95.881 µs | 88.861 µs |
| Four-row clear | 86.586 µs | 79.848 µs |
| Score panel | 13.473 µs | 9.548 µs |
| 120-step gameplay replay | 277.764 µs | 253.084 µs |

## Simulated hour

The [v0.1.2 stress test](soak.txt) forced 216,000 offscreen redraws as fast as possible. Mean work was 60.40 µs per frame, compared with 65.21 and 68.61 µs in the [two saved v0.1.1 runs](../graphics-v0.1.1/README.md#forced-redraws). The highest batch p99 was 88.7 µs and the longest frame took 1.344 ms. No frame exceeded 16.67 ms.

The harness recorded 35,504 cumulative allocated bytes and 3,096 bytes of live heap growth after collection. All 12 collections were forced by the harness. The goroutine count stayed at one.
