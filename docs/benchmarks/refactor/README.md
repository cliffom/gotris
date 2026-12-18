# Refactoring benchmark comparison

Gotris `8702c88` and `a259c8a` ran on the same Apple M4 Max with Go 1.27.5, macOS arm64 and the pinned Turbo Graphics v0.1.0. These measurements use the released graphics library throughout. Both revisions passed their tests before benchmarking.

## Method

The previous revision was extracted with `git archive`. Each revision was compiled with `GOWORK=off go test -buildvcs=false -c` in its own source directory. Five pairs ran sequentially, alternating which binary went first. Each invocation used `-test.run '^$' -test.bench . -test.benchmem -test.benchtime=1s`. The tables use medians. A negative change in time means faster execution.

The [saved score formatting results](../score/README.md) cover drawing and gameplay. The [original baseline](../README.md) also covers gravity, rotation and hard drop. Fresh runs of the previous revision provide a direct comparison under the same conditions.

## CPU time and allocations

[Before samples](micro-before.txt) and [after samples](micro.txt) include all five measurements per operation. Each row's median allocation count and bytes per operation were identical before and after.

| Operation | Before | After | Time change | Bytes/op | Allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: |
| Gravity step | 117.9 ns | 78.44 ns | −33.5% | 0 | 0 |
| Rotate and apply gravity | 153.4 ns | 114.9 ns | −25.1% | 0 | 0 |
| Hard drop into four-row clear | 419.4 ns | 310.5 ns | −26.0% | 0 | 0 |
| Empty field | 45.585 µs | 45.811 µs | +0.5% | 1,440 | 144 |
| 16-row stack | 100.604 µs | 101.877 µs | +1.3% | 10,080 | 1,008 |
| Four-row clear animation | 91.092 µs | 91.742 µs | +0.7% | 9,280 | 928 |
| Score panel | 11.673 µs | 11.885 µs | +1.8% | 60 | 6 |
| 120-step replay | 307.164 µs | 289.009 µs | −5.9% | 28,280 | 2,828 |

The replay was faster in all five pairs. It includes one full repaint and incremental rendering across two seconds of simulated play. Against the previously saved 307.770 µs replay median, the reduction was 6.1%. The draw-only medians rose slightly in the paired runs. The largest absolute increase was 1.273 µs for a full stack redraw. Its new time was within 0.01% of the saved 101.867 µs.

## Forced-redraw stress test

[Before](soak-before.txt) and [after](soak.txt) each ran 216,000 fixed steps, equivalent to an hour of game time. Every step redrew the canvas, including frames that would normally reuse unchanged pixels. The harness collected 12 batches and forced a garbage collection between batches, outside frame timing.

| Metric | Before | After |
| --- | ---: | ---: |
| Mean work per frame | 67.92 µs | 68.13 µs |
| First → last batch median | 70.7 → 70.3 µs | 70.3 → 70.3 µs |
| Highest batch p99 | 95.0 µs | 112.9 µs |
| Longest frame | 1.415 ms | 2.613 ms |
| Work over 16.67 ms | 0 | 0 |
| Cumulative Go bytes allocated | 1,039,696,560 | 1,039,697,232 |
| Go collections including forced samples | 264 | 265 |
| Change in live heap after collection | +17,256 B | +17,512 B |
| Goroutines at start → end | 1 → 1 | 1 → 1 |

Mean work rose 0.3%. The slowest individual frame was longer, with substantial headroom remaining. The new run's retained heap was identical at frames 180,000 and 216,000. There was no sustained slowdown or clear evidence of a growing leak. A simulated hour of offscreen rendering cannot establish long-term native or GPU memory behavior.

## State size and bag refill

On this arm64 build, `reflect.TypeFor[game]().Size()` fell from 3,712 to 656 bytes. The update benchmarks copy a game state on each iteration, so their gains include the effect of that smaller copy.

The fixed replay never exhausts its piece bag. A supplementary benchmark measured one refill and seven draws on [the old code](bag-before.txt) and [the refactor](bag.txt). Median time fell from 94.67 to 42.52 ns per bag (−55.1%). Shuffling in place eliminated the one 64-byte allocation per bag.

This temporary benchmark ran via a Go test overlay with the same five-pair protocol. To reproduce it, add the following function to `benchmark_test.go` in each revision and run `go test -run '^$' -bench '^BenchmarkBag$' -benchmem -count=5`.

```go
func BenchmarkBag(b *testing.B) {
    var bag pieceBag
    for b.Loop() {
        for range len(bag.order) {
            bag.draw()
        }
    }
}
```

## Frame pacing

The [standard replay commands](../README.md#repeat-the-measurements) measured intervals between game updates. The work column includes the update and canvas drawing, excluding waits and presentation. Times are in milliseconds. These tests measure callback cadence, not physical display scanout.

| Run | Frames | Mean FPS | p99 interval | Longest interval | Over 25 ms | p99 work |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| [Saved paced offscreen](../render/paced.txt), `8d37380` | 3,600 | 60.00 | 17.581 | 19.447 | 0 | 0.404 |
| [Paced offscreen](paced.txt), `a259c8a` | 3,600 | 60.00 | 17.604 | 18.037 | 0 | 0.413 |
| [Saved capped window](../score/native.txt), `8702c88` | 1,200 | 60.00 | 17.640 | 28.849 | 2 | 0.400 |
| [Capped window](native.txt), `a259c8a` | 1,200 | 60.00 | 17.627 | 20.674 | 0 | 0.391 |

The capped window had 330 redraws. It allocated 36.48 MB of Go memory cumulatively versus 36.45 MB in the saved run. Over the 20 measured seconds, the live heap after collection rose by 10,728 bytes and goroutines stayed at four. The 60 FPS target held on average, with normal variation around the 16.67 ms interval.

### Uncapped variability

Each window run covered 3,600 updates. The initial result prompted a back-to-back check of both binaries.

| Run | Mean FPS | Median interval | p99 interval | p99 work |
| --- | ---: | ---: | ---: | ---: |
| [Saved](../render/uncapped.txt), `8d37380` | 239.77 | 4.164 ms | 5.248 ms | 0.180 ms |
| [Initial](uncapped.txt), `a259c8a` | 230.99 | 4.172 ms | 8.846 ms | 0.140 ms |
| [Paired before](uncapped-before.txt), `8702c88` | 143.81 | 6.933 ms | 7.700 ms | 0.229 ms |
| [Paired after](uncapped-repeat.txt), `a259c8a` | 143.86 | 6.934 ms | 7.600 ms | 0.285 ms |

The median interval shifted from roughly 4.17 ms to 6.93 ms between sessions. The cause was not measured. The two builds had nearly identical uncapped throughput in the paired check. Use the offscreen benchmarks to compare CPU cost independently of display timing.
