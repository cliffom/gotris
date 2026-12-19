# Turbo Graphics v0.11.1 rendering in Gotris

The pause prompt took **24.2% less time** to draw and the four ghost tiles took **7.4% less time**. Both improved in all six rounds. The 120-step gameplay replay was faster in three rounds and slower in three, so the measurements show no clear overall change.

[Turbo Graphics v0.11.1](https://github.com/cliffom/turbo-graphics/releases/tag/v0.11.1) lowers the minimum width for grouped 2× drawing from eight source pixels to four. Gotris already draws 5×7 letters with `DrawSprite` for labels and `DrawCanvas` for the glitch scene. Both benefit from the new path when fully visible. The 12×11 padded ghost sprites already qualified and benefit from the reduced setup work.

## Offscreen measurements

Times are medians of six 300 ms samples per version on an Apple M4 Max running macOS arm64 and Go 1.27.5. Each round reversed the order of the two builds. The builds used identical Gotris code, including the new [pause prompt benchmark](../../../cmd/gotris/benchmark_test.go). Only the Turbo Graphics version changed.

| Workload | [v0.11.0](before.txt) ns/op | [v0.11.1](after.txt) ns/op | Change |
| --- | ---: | ---: | ---: |
| Pause prompt lettering at 2× | 292.0 | 221.3 | −24.2% |
| Score panel | 2,729 | 2,498.5 | −8.4% |
| Four ghost tiles | 197.9 | 183.3 | −7.4% |
| Horizontal move | 2,890 | 2,863.5 | −0.9% |
| 16-row stack | 61,587.5 | 62,524.5 | +1.5% |
| Glitch scene transition | 701,937 | 701,167 | −0.1% |
| 120-step gameplay replay | 183,103.5 | 180,735 | −1.3% |

Both builds matched all 216 reference frames. The glitch transition allocated 32 bytes in two allocations per operation. All other rows recorded zero allocations. These tests exclude the window loop, so they cannot establish whether window allocations changed.

## Native-scale blocks

A separate v0.11.1 experiment cached one transparent sprite per piece color and block size, cropping the two-pixel outer margin and drawing at 1×. It matched all 216 reference frames. In two 250 ms samples per renderer, [cached sprites](cached-blocks.txt) took 18.5% longer to redraw a stack and 6.3% longer to replay gameplay than [six rectangle fills per block](rectangles.txt). Gotris keeps the rectangle renderer for the board and previews.

## Reproduction

Run these commands from the repository root for each version. Use a separate checkout for the v0.11.0 baseline with the same benchmark code.

```sh
go test -count=1 -run '^TestRenderHashes$' ./cmd/gotris
go test -run '^$' -bench '^Benchmark(Draw|SkyChange)$/^(Stack|Glitch)$' -benchmem -benchtime=300ms -count=6 ./cmd/gotris
go test -run '^$' -bench '^Benchmark(Label2x|DrawScore|DrawGhost|Gameplay|Move)$' -benchmem -benchtime=300ms -count=6 ./cmd/gotris
```

For the alternating order used here, build a test binary per version with `go test -c` and run each group once per binary per round.
