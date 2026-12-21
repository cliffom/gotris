# Turbo Graphics v0.17.0 in Gotris

The [cached viewports](../../development.md#cached-viewports) preserved all 218 reference frames. Redrawing the playfield and all seven preview slots still takes zero heap allocations. The renderer creates the views once per screen.

## Offscreen comparison

The first two builds use Gotris at `3db527a`. The second changes only the [Turbo Graphics dependency](https://github.com/cliffom/turbo-graphics/compare/v0.16.0...v0.17.0). The third uses v0.17.0 and draws through the cached views. The last column compares the two v0.17.0 builds to isolate the renderer change.

| Workload | [v0.16.0](base.txt) ns/op | [v0.17.0](library.txt) ns/op | [v0.17.0 with views](views.txt) ns/op | Change with views |
| --- | ---: | ---: | ---: | ---: |
| 120-step gameplay replay | 177,943 | 178,736 | 180,950 | +1.24% |
| Horizontal move | 3,534 | 3,540 | 3,593 | +1.50% |
| Four ghost tiles | 761.45 | 770.5 | 770.4 | −0.01% |
| 16-row stack | 53,318 | 54,862.5 | 53,637.5 | −2.23% |
| Midway through a four-row clear | 48,626.5 | 49,110 | 50,922 | +3.69% |

Times are medians of six 300 ms samples on an Apple M4 Max with Go 1.27.5 on macOS arm64. All five workloads allocated zero bytes per operation on every build. Sample ranges overlapped for each workload. These measurements exclude the window, GPU and input latency.

The four-row clear showed the largest difference, so we repeated `BenchmarkDraw/FourRowClear` with eight one-second samples per build, reversing the build order each round. The medians were [48,471 ns on v0.16.0](clear-base.txt), [48,160 ns on v0.17.0](clear-library.txt) and [48,109 ns with views](clear-views.txt). The 3.69% increase did not repeat.

## Setup and preview redraws

The [two new benchmarks](../../../cmd/gotris/benchmark_test.go) separate the cost of attaching views to an existing screen from the cost of using them. Each result is the median of [six 300 ms samples](setup.txt).

| Operation | ns/op | Bytes/op | Allocations/op |
| --- | ---: | ---: | ---: |
| Create the renderer and eight views | 198.2 | 784 | 17 |
| Clear and draw Hold and all six Next pieces | 7,227 | 0 | 0 |

During play, only changed slots need repainting. [`TestForegroundReusesViews`](../../../cmd/gotris/draw_test.go) checks that even a full foreground redraw stays allocation-free.

## Reproduction

For each build, run the following from the repository root with the same Go toolchain. To prepare the dependency-only build, use a separate checkout of `3db527a` and run `go get github.com/cliffom/turbo-graphics@v0.17.0` followed by `go mod tidy`.

```sh
make check-render-hashes
go test -run '^$' -bench '^Benchmark(Gameplay|Move|DrawGhost)$|^BenchmarkDraw$/^(Stack|FourRowClear)$' -benchmem -benchtime=300ms -count=6 ./cmd/gotris
```

For the interleaved results above, compile each build with `go test -c -o <binary> ./cmd/gotris`. Take one sample per binary in each round, using each of the six possible build orders once. Pass the flags above to each binary with the `-test.` prefix and omit `-count=6` and the package path.

Run the setup and preview benchmarks on the viewport build.

```sh
go test -run '^$' -bench '^Benchmark(NewRenderer|DrawPreviews)$' -benchmem -benchtime=300ms -count=6 ./cmd/gotris
```
