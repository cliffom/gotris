# Turbo Graphics v0.16.0 in Gotris

The [upgrade from v0.11.2](https://github.com/cliffom/turbo-graphics/compare/v0.11.2...v0.16.0) preserved all 216 reference frames. Median times for gameplay, movement, the 16-row stack and both sky transitions changed by less than 1%. The new drawing APIs give Gotris several ways to add visual cues without changing the game loop.

## Where the new APIs fit

| Release | Opportunity in Gotris |
| --- | --- |
| [v0.15.0 patterned fills](https://github.com/cliffom/turbo-graphics/blob/v0.16.0/fill_style.go) | The custom fill experiment below tests whether an 8×8 tile can simplify drawing the 5×7 font. |
| [v0.14.0 styled lines](https://github.com/cliffom/turbo-graphics/blob/v0.16.0/line_style.go) | [`newDashedGhost`](../../../cmd/gotris/draw.go) restarts the dash pattern on each edge so the landing outline has matching corners. |
| [v0.16.0 pens](https://github.com/cliffom/turbo-graphics/blob/v0.16.0/pen.go) and [v0.12.0 polygons](https://github.com/cliffom/turbo-graphics/blob/v0.16.0/polygon.go) | A new [sky](../../../cmd/gotris/sky.go) could use `Pen.LineBy` for a stepped skyline and `FillPolygon` for silhouettes. The current mountain generator deliberately varies each three-pixel band. A straight polygon edge would change that texture. |
| [v0.12.0 rounded rectangles](https://github.com/cliffom/turbo-graphics/blob/v0.16.0/rounded.go) | `FillRoundRectangle` could draw each [panel](../../../cmd/gotris/draw.go) layer in one call. Its curved corners would change the existing five-pixel square cutouts. |
| [v0.13.0 scaled text](https://github.com/cliffom/turbo-graphics/blob/v0.16.0/text.go) | Use `TextSize` and `TextScaled` together for a future diagnostics overlay. Their 7×13 cells include a trailing gap. The [HUD font](../../../cmd/gotris/font.go) uses 5×7 glyphs, excludes the last gap and draws custom arrow symbols. Keep its existing measurements. |

## Offscreen measurements

Each time is the median of six 300 ms samples on an Apple M4 Max with Go 1.27.5 on macOS arm64. Both versions used the same Gotris code at `8f88e0c`, before the switch to dashed ghost outlines. Each ran first in three of their six pairings. These benchmarks exclude the window, GPU and input latency.

| Workload | [v0.11.2](before.txt) ns/op | [v0.16.0](after.txt) ns/op | Change | Allocations/op on both |
| --- | ---: | ---: | ---: | ---: |
| 120-step gameplay replay | 178,502.5 | 176,973 | −0.86% | 0 |
| Horizontal move | 2,801 | 2,813 | +0.43% | 0 |
| 16-row stack | 60,940.5 | 61,135.5 | +0.32% | 0 |
| Sunset transition | 383,391.5 | 383,439 | +0.01% | 1 |
| Glitch transition | 688,563 | 686,379.5 | −0.32% | 2 |
| Startup sprite cache | 17,402 | 18,134 | +4.21% | 352 |

## Custom fill experiment

An 8×8 `FillCustom` tile can hold one 5×7 glyph. The [trial build](trial.txt) replaced the pixel loop in [`drawGlyph`](../../../cmd/gotris/font.go) with the following code after `ClearTransparent`. The left shift aligns each row with the high bit of the tile. The small canvas keeps the tile origin at the glyph's top left.

```go
style := graphics.FillStyle{Pattern: graphics.FillCustom}
for y, bits := range glyph {
    style.Rows[y] = bits << (8 - glyphWidth)
}
canvas.FillRectangleWithStyle(0, 0, glyphWidth-1, glyphHeight-1, style, ink)
```

The trial matched all 216 frames. Compared with the existing v0.16.0 renderer, median cache construction took 6.2% longer (19,257.5 ns) and the glitch transition took 0.69% longer (691,115.5 ns). Allocation counts stayed the same. Gotris keeps the pixel loop.

## Reproduction

Run the following from the repository root for each dependency version. For the trial, use v0.16.0 with the substitution above and measure only `SpriteCache` and `SkyChange/Glitch`.

```sh
go test -count=1 -run '^TestRenderHashes$' ./cmd/gotris
go test -run '^$' -bench '^Benchmark(Gameplay|Move|SpriteCache)$|^Benchmark(Draw|SkyChange)$/^(Stack|Glitch|Sunset)$' -benchmem -benchtime=300ms -count=6 ./cmd/gotris
```

For the interleaved measurements here, build each test binary with `go test -c` and take one sample per build per round. Run each of the six possible build orders once.
