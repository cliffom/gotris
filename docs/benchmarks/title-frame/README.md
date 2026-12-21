# Title and playfield frame

Drawing only the ten-pixel border reduced median scenery transition time by **11.4% to 21.2%** compared with the fifteen-view renderer. The 120-step gameplay replay took 0.25% longer and still allocated nothing. All three builds matched the same 218 reference frames.

## What changed

The original renderer at `aa969a2` painted the playfield as a filled panel. Each of four color layers covered most of the 300×580 panel twice, then the foreground pass cleared the 280×560 interior. The middle build adds the [title and frame views](../../development.md#cached-viewports) and retains the filled panel. The final build draws four edge strips per color, leaving the interior for the playfield.

## Offscreen measurements

Times are medians of six 300 ms samples per build on an Apple M4 Max with Go 1.27.5 and Turbo Graphics v0.17.0 on macOS arm64. The last column compares the final build with the original. The scenery tests include a full repaint of the backdrop and foreground. They exclude window presentation, GPU time and input latency.

| Workload | [15 views](before.txt) ns/op | [17 views, filled](filled.txt) ns/op | [17 views, border only](after.txt) ns/op | Change vs. 15 views |
| --- | ---: | ---: | ---: | ---: |
| Renderer setup | 296 | 335.7 | 337.05 | +13.87% |
| 120-step gameplay replay | 170,461 | 168,625.5 | 170,889 | +0.25% |
| Sunset | 376,576 | 372,780.5 | 296,667.5 | −21.22% |
| Moonlight | 374,251.5 | 373,920.5 | 296,022.5 | −20.90% |
| Aurora | 533,929 | 536,213.5 | 451,603.5 | −15.42% |
| Sunrise | 376,063 | 379,217.5 | 299,393.5 | −20.39% |
| Glitch | 668,422.5 | 681,164 | 592,305.5 | −11.39% |

Setup on an existing screen grew from 1,448 bytes in 31 allocations to 1,640 bytes in 35 allocations. All three builds allocated 16 bytes once per scenery change except for glitch, which used 32 bytes in two allocations. The gameplay replay reuses the backdrop, so it does not exercise the border optimization.

### Isolated drawing costs

The [new benchmarks](../../../cmd/gotris/benchmark_test.go) use the same cached views in both builds. Drawing the border alone took **91.75% less time** than filling the frame. Title measurements include the shadow and edge, plus the cyan and red lettering in the glitch case. They exclude the full-screen scanline effect. All three operations allocated zero bytes.

| Workload | Filled frame, ns/op | Border only, ns/op |
| --- | ---: | ---: |
| Playfield frame | 85,870 | 7,086.5 |
| Normal title | 5,148 | 5,190.5 |
| Glitch title | 8,500.5 | 8,584 |

[`TestPlayfieldFrame`](../../../cmd/gotris/draw_test.go) compares the new border against a filled panel with the original interior restored. This catches writes a later field clear would hide. `TestTitleBounds` checks the lettering's footprint before scanlines shift the pixels.

## Reproduction

Use `aa969a2` for the original build. For the intermediate build, use the final source and substitute `panel(r.frame)` for `drawFrame(r.frame)` in both `backdrop` and `BenchmarkDrawFrame`. Run the following from each build's repository root. The original build runs only the benchmarks it contains.

```sh
make check-render-hashes
go test -run '^$' -bench '^Benchmark(NewRenderer|Gameplay|DrawFrame|DrawTitle|SkyChange)$' -benchmem -benchtime=300ms -count=6 ./cmd/gotris
```

For the interleaved measurements above, compile each build with `go test -c -o <binary> ./cmd/gotris`. Run the three binaries once per round in each of the six possible orders. Use the same benchmark expression with `-test.run='^$'`, `-test.bench`, `-test.benchmem` and `-test.benchtime=300ms`.
