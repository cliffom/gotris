# Cached score panel and playfield overlays

The [eleven-view renderer](../../development.md#cached-viewports) adds a score panel on the screen and two nested views inside the playfield. Help has its own view. Ready, pause and game over share the other one. All 218 reference frames matched the eight-view renderer at `f6d16b7`.

## Results

Creating the three additional views costs **280 extra bytes and six allocations per screen**. The median setup time increased by 62.4 ns. All measured redraws and gameplay replays remained allocation-free.

| Workload | [Eight views](before.txt) ns/op | [Eleven views](after.txt) ns/op | Change |
| --- | ---: | ---: | ---: |
| Set up renderer on an existing screen | 157.7 | 220.1 | +39.57% |
| Update all score values | 2,423.5 | 2,436 | +0.52% |
| Draw Help | 61,781.5 | 61,362.5 | −0.68% |
| Draw pause message | 8,926 | 8,924.5 | −0.02% |
| Draw pause hint lettering only | 213.8 | 214.2 | +0.19% |
| Horizontal move | 3,411 | 3,398.5 | −0.37% |
| 120-step gameplay replay | 171,291.5 | 169,231.5 | −1.20% |

Setup grew from 784 bytes in 17 allocations to 1,064 bytes in 23 allocations. All other sample ranges overlapped. The differences give little evidence of a change in drawing speed.

[`BenchmarkDrawScore`](../../../cmd/gotris/benchmark_test.go) includes the three background fills and dynamic labels. The headings and border are part of the backdrop. `BenchmarkDrawOverlay` measures the panel and text alone. The pause case exercises the same code as ready and game over. Closing an overlay also requires repainting the underlying field. [`TestIncrementalDraw`](../../../cmd/gotris/draw_test.go) checks those transitions against a full repaint.

## Reproduction

Both builds used Turbo Graphics v0.17.0 and Go 1.27.5 on an Apple M4 Max running macOS arm64. Each time is the median of six 300 ms samples. The benchmarks run offscreen and exclude window presentation and input latency.

Run the following from the repository root for the eleven-view build.

```sh
make check-render-hashes
go test -run '^$' -bench '^Benchmark(NewRenderer|DrawScore|DrawOverlay|Label2x|Gameplay|Move)$' -benchmem -benchtime=300ms -count=6 ./cmd/gotris
```

For the eight-view baseline, copy only `BenchmarkDrawOverlay` into `cmd/gotris/benchmark_test.go` at `f6d16b7` and replace `r.drawOverlay(&tc.g)` with the previous call, `drawMessage(r.screen, &tc.g)`.

For the interleaved measurements, compile each build with `go test -c -o <binary> ./cmd/gotris`. Run each binary once per round for six rounds, alternating which runs first. Use the same benchmark expression with `-test.run`, `-test.bench`, `-test.benchmem` and `-test.benchtime=300ms`.
