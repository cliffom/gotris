# Next and Hold panels and the Mute and Help buttons

The [fifteen-view renderer](../../development.md#cached-viewports) adds four screen views. Next and Hold contain the seven existing preview slots. Mute and Help share one button drawing function. All 218 reference frames matched the eleven-view renderer at `66a0119`.

## Results

Creating the four views adds **384 bytes and eight allocations once per screen**. Setup went from 1,064 bytes in 23 allocations to 1,448 bytes in 31 allocations. The preview, Mute, movement and gameplay benchmarks stayed allocation-free.

| Workload | [Eleven views](before.txt) ns/op | [Fifteen views](after.txt) ns/op | Change |
| --- | ---: | ---: | ---: |
| Create renderer on an existing screen | 218.6 | 293.65 | +34.33% |
| Redraw all seven preview slots | 7,113 | 7,104 | −0.13% |
| Toggle the Mute button | 2,185.5 | 2,347.5 | +7.41% |
| Horizontal move | 3,394 | 3,396 | +0.06% |
| 120-step gameplay replay | 168,490 | 169,221 | +0.43% |
| Switch to sunset | 374,087 | 374,546 | +0.12% |

The sunset transition includes the whole landscape, the Next heading and divider, both preview panel borders, the Help button and a full foreground repaint. Both builds allocated 16 bytes in one allocation per transition.

### Mute timing

[`BenchmarkMuteButton`](../../../cmd/gotris/benchmark_test.go) alternates Mute and Unmute through the incremental panel update. Each operation draws one button. Times in both builds clustered near 2.03 µs and 2.35 µs. In the first six rounds, three samples fell in the faster group with eleven views and two with fifteen views.

Repeating the comparison with sixteen 500 ms samples per build put eight samples from each build in each group. The median went from [2,188.5 ns](mute-before.txt) to [2,191 ns](mute-after.txt), a 0.11% increase. The larger difference in the first run did not persist.

[`TestSelectivePanelUpdates`](../../../cmd/gotris/draw_test.go) marks pixels that an unnecessary repaint would erase. It checks that dimming Hold preserves the held piece, changing the first Next slot leaves the smaller slots alone and toggling sound preserves the Help button.

## Reproduction

The table reports medians of six 300 ms samples per build on an Apple M4 Max running macOS arm64, Go 1.27.5 and Turbo Graphics v0.17.0. These offscreen benchmarks exclude window presentation and input latency.

For the eleven-view baseline, copy only `BenchmarkMuteButton` into `cmd/gotris/benchmark_test.go` at `66a0119`. Run the following from the repository root for each build.

```sh
make check-render-hashes
go test -run '^$' -bench '^Benchmark(NewRenderer|DrawPreviews|MuteButton|Gameplay|Move)$|^BenchmarkSkyChange$/^Sunset$' -benchmem -benchtime=300ms -count=6 ./cmd/gotris
go test -run '^$' -bench '^BenchmarkMuteButton$' -benchmem -benchtime=500ms -count=16 ./cmd/gotris
```

For the interleaved results above, compile each build with `go test -c -o <binary> ./cmd/gotris`. Run each binary once per round in a new process, alternating which runs first. Pass the same flags with the `-test.` prefix, omitting the count and package path.
