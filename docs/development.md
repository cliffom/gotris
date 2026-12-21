# Developing Gotris

Run these commands from the repository root with Go 1.27.5 or newer.

```sh
go run ./cmd/gotris
go build -o bin/ ./cmd/gotris
go test ./...
go vet ./...
```

The build creates `bin/gotris` on macOS and Linux or `bin/gotris.exe` on Windows. To use Turbo Go, open `main.go` from the command directory and press **Ctrl+R**.

```sh
cd cmd/gotris
tgo main.go
```

## Check a change

The [Go checks workflow](../.github/workflows/check.yml) runs `make check` on macOS for pushes to `main` and for pull requests. Use the same command locally.

`make check` runs all tests, checks Go formatting with `gofmt -l cmd`, verifies `go.mod` and `go.sum` with `go mod tidy -diff`, and runs `go vet ./...`. The checks leave source files, module files and saved visual references unchanged. They require neither FFmpeg nor a game window.

Use `make test` for just the test suite. It includes the render comparison and the gameplay replay.

## Regenerate the gameplay demo

Run `make demo` from the repository root with `ffmpeg` on your `PATH`. The FFmpeg build needs the `libx264rgb`, `libx264` and AAC encoders and the `palettegen` and `paletteuse` filters.

The target plays a fixed 13-second sequence offscreen using the current game renderer and sound effects. It replaces the [looping 30 fps GIF](images/gotris-gameplay.gif) and [60 fps MP4 with sound](videos/gotris-gameplay.mp4) only after both encodes succeed. Neither file needs to exist beforehand.

To change the sequence, edit the starting board, pieces and timed controls in [demo_test.go](../cmd/gotris/demo_test.go). Regular Go tests check that the replay ends with a four-row perfect clear without running FFmpeg.

## Source layout

The game is a single Go command in [cmd/gotris](../cmd/gotris/). Tests live beside the files they exercise.

| Area | Files |
| --- | --- |
| Animation loop and frame pacing | [main.go](../cmd/gotris/main.go) |
| Keyboard and controller input, repeat timing and gamepad detection | [input.go](../cmd/gotris/input.go), [controller.go](../cmd/gotris/controller.go) |
| Movement, collisions, locking and piece selection | [game.go](../cmd/gotris/game.go), [piece.go](../cmd/gotris/piece.go) |
| Rotation, wall kicks, T-spins and points | [rotation.go](../cmd/gotris/rotation.go), [scoring.go](../cmd/gotris/scoring.go) |
| Playfield, previews and prompts | [draw.go](../cmd/gotris/draw.go), [hud.go](../cmd/gotris/hud.go) |
| Backgrounds and lettering | [sky.go](../cmd/gotris/sky.go), [font.go](../cmd/gotris/font.go) |
| Sound synthesis and playback | [sound.go](../cmd/gotris/sound.go) |

Gotris uses the standalone [Turbo Graphics](https://github.com/cliffom/turbo-graphics) module for drawing, keyboard input and gamepad input. Import it as `graphics "github.com/cliffom/turbo-graphics"`. Turbo Go is optional. Gotris calls Ebitengine directly to manage VSync on macOS and plays synthesized sound effects through Oto.

## Cached viewports

[`newRenderer`](../cmd/gotris/draw.go) creates seventeen views with [`Canvas.View` in Turbo Graphics v0.17.0](https://github.com/cliffom/turbo-graphics/blob/v0.17.0/canvas.go#L88-L119). All views share the 900×612 screen's pixels. Each view starts at local (0, 0) and clips drawing to its bounds. View rectangles use the immediate parent's coordinates and exclude the right and bottom edges. Drawing calls such as `FillRectangle` include both endpoints.

| Region | Parent | Views | Pixels per view | Cell size |
| --- | --- | ---: | ---: | ---: |
| Game title | Screen | 1 | 220×50 | — |
| Playfield frame | Screen | 1 | 300×580 | — |
| Playfield | Playfield frame | 1 | 280×560 | 28 |
| Help overlay | Playfield | 1 | 280×412 | — |
| Ready, pause and game-over messages | Playfield | 1 | 274×104 | — |
| Next panel | Screen | 1 | 212×416 | — |
| First Next piece | Next panel | 1 | 160×80 | 40 |
| Remaining Next pieces | Next panel | 5 | 96×48 | 24 |
| Hold panel | Screen | 1 | 212×108 | — |
| Held piece | Hold panel | 1 | 104×52 | 26 |
| Score panel | Screen | 1 | 212×232 | — |
| Mute and Help buttons | Screen | 2 | 124×44 | — |

### Drawing order

1. [`backdrop`](../cmd/gotris/hud.go) paints the landscape on the screen. `drawTitle` draws the lettering, edge and shadow in the title view at (34, 73). The glitch scene also offsets cyan and red copies five pixels to either side.
2. In the glitch scene, [`corruptSky`](../cmd/gotris/sky.go) uses the title and playfield bounds to keep random tiles away from the lettering and board. It shifts scanlines across the entire screen, including the title, before drawing any panels.
3. The renderer draws the playfield frame, static panel artwork and Help button. [`drawFrame`](../cmd/gotris/draw.go) uses the panel palette and stepped corners. Its four strips per color stop at the inner edge of the ten-pixel border.
4. The foreground pass updates the dynamic panels and playfield, then draws any overlay last. A backdrop change requires a full foreground repaint because the landscape overwrites the shared pixels.

### Incremental updates

The frame starts at screen pixel (300, 16). The field starts at (10, 10) inside the frame, so its origin is (310, 26) on screen. `drawField` places each visible tile at `(x*cell, y*cell)`. It clears the field after a message or on a full repaint. During play it redraws only changed tiles.

The Next and Hold panels each center their preview slots using the panel width. Moving a panel moves its heading and slots together. [`drawPreviews`](../cmd/gotris/hud.go) clears only changed four-column, two-row slots. The Hold heading can dim independently of the held piece.

Both buttons use [`drawButton`](../cmd/gotris/hud.go). The Help button is part of the backdrop. The Mute button redraws on a full foreground repaint or when the sound setting changes.

When Mute is the only visible change, [`drawForeground`](../cmd/gotris/draw.go) keeps the board and any open overlay in place. It updates the Mute button and, if Help is open, [`redrawMuteHint`](../cmd/gotris/hud.go) erases the previous action and draws the new one in the same row. Clearing the old text width removes both ends of UNMUTE when the shorter MUTE label replaces it.

The renderer compares the final state of a batch of ticks with the last drawn state. [`redrawSince`](../cmd/gotris/main.go) already ignores changes to the fall and placement timers. If a move, row clear or overlay transition accompanies Mute, the renderer follows its usual incremental path. A scenery change still repaints the whole screen. See the [Mute redraw measurements](benchmarks/mute-redraw/README.md) for the cost in each game state.

The score panel uses one view for its border, headings and values. [`drawScoreFrame`](../cmd/gotris/hud.go) draws the static parts with the backdrop. During play, `drawScore` clears only changed groups of values and scales long labels to fit.

Help and the shared message panel are centered inside the playfield. Their top-left corners are (0, 74) and (3, 228) in playfield coordinates. Help takes precedence over a message. Both views write directly into the board, so the renderer repaints the field before switching or dismissing an overlay.

The game presents the root screen with `AnimateFixed`, and the demo recorder and render tests read that same full canvas.

[`BenchmarkNewRenderer`](../cmd/gotris/benchmark_test.go) measures setup. `BenchmarkDrawTitle` and `BenchmarkDrawFrame` isolate the two decorations. The [title and frame comparison](benchmarks/title-frame/README.md) measures how drawing only the border affects all five scenery transitions. Earlier reports cover [preview panels and buttons](benchmarks/preview-panels/README.md), [scores and overlays](benchmarks/hud-viewports/README.md) and the [original eight views](benchmarks/graphics-v0.17.0/README.md).

## Blocks, sprites and lettering

Solid blocks on the board and in the Next and Hold previews share the [block renderer](../cmd/gotris/draw.go). It draws six overlapping rectangles per block. The first two form the side edges. The remaining four draw the bottom lip, light center, colored face and ivory highlight. See the [v0.4.1 benchmarks](benchmarks/graphics-v0.4.1/README.md) for the effects of the library upgrade and the renderer change.

At startup the renderer draws each cached 5×7 glyph and 22×22 ghost outline on a small Turbo Graphics canvas. It calls `ClearTransparent` before each drawing and `Sprite` to save an independent copy. The title and dimmed Hold label cache only the characters they need.

[Turbo Graphics v0.11.1](https://github.com/cliffom/turbo-graphics/releases/tag/v0.11.1) processes fully visible, unflipped 2× draws in groups of four source pixels starting at a width of four. The existing 5×7 glyphs qualify in both `DrawSprite` and `DrawCanvas`. `BenchmarkLabel2x` measures the pause prompt lettering alone.

All seven pieces share one [dashed ivory ghost](gameplay.md#landing-outline) sprite. At startup, `newDashedGhost` pairs one-pixel strokes to draw three short dashes along each edge. The renderer draws the sprite at 1× in each landing cell. `BenchmarkDrawGhost` measures the four sprite draws alone and `BenchmarkMove` measures the whole move.

The arcade glitch background reuses one 5×7 canvas for all its colored tiles. Each time the scene is painted, `drawGlyph` clears that canvas and draws a character. `DrawCanvas` immediately copies the opaque pixels to the screen at 2× scale. The renderer can then reuse the canvas for the next tile. The cyan and red title lettering still uses cached sprites.

`BenchmarkSpriteCache` measures construction of eight fonts, one outline and the reusable canvas. Keep its font subsets in sync with the initializers in `font.go`, `hud.go` and `sky.go`. `BenchmarkSkyChange/Glitch` measures the transition that draws the tiles. See the [v0.4.0 benchmarks](benchmarks/graphics-v0.4.0/README.md) for memory use and timings.

## Checking a Turbo Graphics upgrade

Run `make check-render-hashes` before and after upgrading. It runs only `TestRenderHashes` with the test cache disabled. The test compares 218 offscreen frames against the [saved SHA-256 hashes](../cmd/gotris/testdata/render_hashes.txt). Each hash covers the full canvas in row-major RGB order.

| Frame indices | Coverage |
| --- | --- |
| 0–119 | Gameplay replay, including idle steps that retain the previous picture |
| 120–147 | Playing, paused, game-over and ready screens for each of the seven pieces |
| 148–211 | Four-row clear animation sampled every 5 ms |
| 212–214 | Northern lights, sunrise and arcade glitch at levels 7, 10 and 13 |
| 215 | Help screen and unmute prompt with sound muted |
| 216–217 | A T piece above its dashed landing outline, then Help with sound on |

The first mismatch reports the frame, scene and both hashes. Investigate unexpected differences before changing the baseline. For an intentional visual change, inspect the new rendering, then regenerate and review the affected entries.

```sh
make update-render-hashes
git diff -- cmd/gotris/testdata/render_hashes.txt
make test
```

To update the [gameplay GIF and MP4](#regenerate-the-gameplay-demo) at the same time, use `make refresh` in place of `make update-render-hashes`. This requires FFmpeg.

Without Make, run `go test -count=1 -run '^TestRenderHashes$' ./cmd/gotris` to check the hashes. Append `-args -update-render-hashes` to regenerate them.

## Performance

Gotris uses Turbo Graphics `AnimateFixed` at 60 ticks per second with `MaxFPS: 120`. The window can sample controls twice per tick when the display keeps up. Turbo Graphics buffers button and key transitions until the next tick. A tap can register even if the button has already been released. A disconnect can arrive with a new controller already connected.

[Turbo Graphics v0.11.2](https://github.com/cliffom/turbo-graphics/releases/tag/v0.11.2) reuses an unchanged window image for up to three consecutive draws. A changed canvas, a new target or viewport, or a return to focus triggers an immediate repaint. The [release comparison](benchmarks/graphics-v0.11.2/README.md) measures the effect on window allocations and controller latency.

Each tick updates input, gameplay and sound. The renderer compares the last picture with the final state after each batch of ticks. An unchanged frame reuses the canvas. The live game distributes fractional nanoseconds across ticks so 30 ticks take exactly 500 ms. The benchmark and reference replay retain their original 16,666,666 ns step for comparisons across versions.

Turbo Graphics suspends callbacks while the window is unfocused. Returning to the window or encountering a gap longer than 250 ms pauses active play through `Input.Interrupted()`. On macOS, Gotris disables VSync during focused controller play and restores it on focus loss, disconnect or exit.

Run `make bench` to measure execution time and memory allocations without opening a window. You can also run the same benchmarks directly with Go.

```sh
go test -run '^$' -bench . -benchmem ./cmd/gotris
```

Run `make bench-all` for the [full benchmark suite](benchmarks/README.md#run-the-full-suite). It needs a desktop display for three windowed replays. The [v0.11.0 report](benchmarks/graphics-v0.11.0/README.md) compares the old frame clock with the capped fixed loop. The [earlier clock comparison](benchmarks/animate-fixed/README.md) measured v0.9.2 before the window cap was available.
