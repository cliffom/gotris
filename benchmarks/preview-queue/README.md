# Six-piece preview queue

Drawing the five extra previews cost about **7.3 µs per queue refresh** in the gameplay replay. Both versions rendered without heap allocations and requested the same number of texture uploads.

Measured December 17, 2026 on an Apple M4 Max with Go 1.27.5, macOS arm64 and Turbo Graphics v0.1.2. Gotris `7807617` displayed one preview. Gotris `af76729` displays six, moves Hold above Next and puts the controls in a Help overlay. Both revisions passed their own tests, including the 212 reference frames.

## Comparison with the previous baseline

Times are medians in microseconds. The last column compares the current build with the saved v0.1.2 results. The fresh runs used six one-second samples per workload. All samples recorded 0 B/op and 0 allocs/op.

| Workload | [Saved baseline](../graphics-v0.1.2/micro.txt) | [Fresh previous build](micro-before.txt) | [Six previews](micro.txt) | Change vs saved |
| --- | ---: | ---: | ---: | ---: |
| Empty field | 41.719 | 42.319 | 48.205 | +15.5% |
| 16-row stack | 88.861 | 89.486 | 95.546 | +7.5% |
| Four-row clear | 79.848 | 80.524 | 86.561 | +8.4% |
| Score panel | 9.548 | 9.600 | 9.637 | +0.9% |
| 120-step replay | 253.084 | 252.982 | 264.432 | +4.5% |

## Isolating the five extra previews

The new layout also shrinks the first preview and Hold. To keep those changes constant, a temporary Go overlay on `af76729` limited the loop in `drawPanels` to `range g.next[:1]`. All six entries remained in the game state. The [one-visible-preview build](micro-one.txt) took 40.601, 87.760 and 78.813 µs for the three full redraws. Showing all six added 7.60–7.79 µs. The two revisions and the overlay ran sequentially in all six possible orders.

Replay timings varied between processes. For a closer comparison, [ten pairs in a single process](paired.txt) alternated which count ran first, using the same canvas, game state storage and replay. Six previews took longer in all ten pairs. The medians were 248.199 µs for one and 262.889 µs for six (+5.9%). The median paired difference was 14.67 µs across two refreshes.

Separate headless traces of the [previous](trace-before.txt) and [current](trace.txt) builds counted Next draws and calls to the upload function in Turbo Graphics' `syncFrame`. Each 120-step replay repainted Next on step 0 (full redraw) and step 80 (spawn after the clear). Swapping an occupied Hold slot left Next unchanged. Across 1,200 measured updates both builds requested 330 redraws and 280 uploads. The retained RGBA buffer matched the canvas at every step. These counts describe upload decisions. Actual GPU bandwidth was outside the test.

<details>
<summary>Reproduce the one-process comparison</summary>

In a temporary copy of `af76729`, use `range g.next[:shown]` in `drawPanels`. Add this test file and run `go test -run '^$' -bench '^BenchmarkPreviewCount$' -benchmem -benchtime=500ms`. Each replay starts with a full repaint. The one-preview variant intentionally leaves the five smaller slots alone.

```go
package main

import (
	"strconv"
	"testing"
)

var shown = previewCount

func BenchmarkPreviewCount(b *testing.B) {
	s := benchmarkCanvas()
	var g game
	for round := range 10 {
		for i := range 2 {
			shown = 1
			if (round+i)%2 != 0 {
				shown = previewCount
			}
			b.Run(strconv.Itoa(shown), func(b *testing.B) {
				for b.Loop() {
					for step := range cycle {
						replay(s, &g, step, false)
					}
				}
			})
		}
	}
}
```

</details>

## Simulated hour

The stress test deliberately repaints all previews on each of 216,000 offscreen frames. Normal play reuses unchanged slots.

| Metric | [Saved baseline](../graphics-v0.1.2/soak.txt) | [Fresh previous build](soak-before.txt) | [Six previews](soak.txt) |
| --- | ---: | ---: | ---: |
| Mean work per frame | 60.40 µs | 60.87 µs | 65.88 µs |
| Worst batch p99 | 88.7 µs | 81.0 µs | 85.9 µs |
| Longest frame | 1.344 ms | 2.857 ms | 0.176 ms |
| Frames over 16.67 ms | 0 | 0 | 0 |
| Cumulative allocated bytes including harness | 35,504 | 41,816 | 36,368 |
| Live heap change after collection | +3,096 B | +8,544 B | +2,776 B |
| Automatic garbage collections | 0 | 0 | 0 |

Each run had 12 forced collections and one goroutine. The first and last batch medians with six previews were 68.8 and 69.4 µs.

## Capped native window

Each [native run](../README.md#repeat-the-measurements) measured 1,200 updates after 240 warm-up steps. The first pair ran the previous build first. The repeat reversed the order. We excluded three incomplete attempts while the display was asleep or the window lacked focus.

| Run | Mean FPS | p99 interval | Longest interval | Over 25 ms | p99 game work | Go bytes allocated |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| [Saved baseline](../graphics-v0.1.2/native.txt) | 60.00 | 17.529 ms | 17.658 ms | 0 | 0.369 ms | 31,734,008 |
| [Previous](native-before.txt) | 60.00 | 17.513 ms | 29.078 ms | 1 | 0.381 ms | 31,794,472 |
| [Six previews](native.txt) | 60.00 | 17.542 ms | 17.687 ms | 0 | 0.433 ms | 31,755,080 |
| [Six previews, repeat](native-repeat.txt) | 60.00 | 17.530 ms | 19.074 ms | 0 | 0.309 ms | 31,720,080 |
| [Previous, repeat](native-before-repeat.txt) | 60.00 | 17.634 ms | 17.660 ms | 0 | 0.423 ms | 31,721,616 |

The queue added measurable drawing work when it refreshed. In the two short native comparisons there was no consistent increase in p99 update intervals or cumulative Go allocations. Game work excludes waiting and presentation. Update intervals measure callback cadence, so they cannot establish physical display timing.
