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

## Desktop releases

Publishing a GitHub release for a version tag on `main` starts [Release binaries](../.github/workflows/release.yml). The workflow builds and checks the tagged game, [signs and notarizes the Mac app](macos-signing.md), then generates `SHA256SUMS` from the final archives. It launches the downloads on Intel and Apple silicon Macs and on x64 and Arm64 Windows and Linux runners. Only the publish job has repository write access. It verifies the tag still points to the built commit before attaching the five archives and checksums.

For an older release without binaries, run **Actions → Release binaries → Run workflow** on `main` and enter its existing tag. The workflow uses the current packaging tools and icon with the tagged game's source and dependencies. Manual runs sign, notarize and test by default. Select **Attach the verified archives to the existing release** only when ready to publish. The workflow never moves tags or overwrites existing assets.

Local packages and pull requests use ad hoc Mac signatures. On macOS with Xcode command line tools, run `bash packaging/build.sh` for the current commit or `bash packaging/build.sh v0.1.0` for that tag. Look in `bin/release/<tag>/` (`v0.0.0` for the untagged test). Run `shasum -a 256 -c SHA256SUMS` there to verify the archives. Use `bash packaging/test-sign-macos.sh` to test signing failure paths with simulated Apple tools and dummy credentials.

The [app icon](../cmd/gotris/icon.png) uses the blue menu gopher. The build embeds it in the Mac app bundle and Windows executable and ships it alongside the Linux desktop entry. Source builds set the Dock or window icon once at startup. Some Linux desktops use only the launcher icon.

The [artwork notice](../NOTICE) ships beside the executable on Windows and Linux and in `Gotris.app/Contents/Resources/NOTICE` on macOS. Builds of older tags that lack a notice use the packaging checkout’s copy.

### Linux launcher

To add Gotris to your application menu, run these commands inside the extracted Linux directory with `~/.local/bin` on your PATH.

```sh
install -Dm755 gotris ~/.local/bin/gotris
install -Dm644 NOTICE ~/.local/share/doc/gotris/NOTICE
install -Dm644 gotris.png ~/.local/share/icons/hicolor/256x256/apps/gotris.png
install -Dm644 gotris.desktop ~/.local/share/applications/gotris.desktop
```

## Regenerate the gameplay demo

Run `make demo` from the repository root with `ffmpeg` on your `PATH`. The FFmpeg build needs the `libx264rgb`, `libx264` and AAC encoders and the `palettegen` and `paletteuse` filters.

The target plays a fixed 13-second sequence offscreen using the current game renderer and sound effects. It replaces the [looping 30 fps GIF](images/gotris-gameplay.gif) and [60 fps MP4 with sound](videos/gotris-gameplay.mp4) only after both encodes succeed. Neither file needs to exist beforehand.

To change the sequence, edit the starting board, pieces and timed controls in [demo_test.go](../cmd/gotris/demo_test.go). Regular Go tests check that the replay ends with a four-row perfect clear without running FFmpeg.

## Source layout

The game is a single Go command in [cmd/gotris](../cmd/gotris/). Tests live beside the files they exercise.

| Area | Files |
| --- | --- |
| Animation loop and frame pacing | [main.go](../cmd/gotris/main.go) |
| Title screen, mode selection and transitions | [menu.go](../cmd/gotris/menu.go), [menu_draw.go](../cmd/gotris/menu_draw.go) |
| Pause, Options and menu navigation | [options.go](../cmd/gotris/options.go) |
| Resume countdown and quit confirmation | [countdown.go](../cmd/gotris/countdown.go), [quit.go](../cmd/gotris/quit.go) |
| Versus matches, attacks and computer input | [versus.go](../cmd/gotris/versus.go), [computer.go](../cmd/gotris/computer.go) |
| Keyboard and controller input, repeat timing and gamepad detection | [input.go](../cmd/gotris/input.go), [controller.go](../cmd/gotris/controller.go) |
| Movement, collisions, locking and piece selection | [game.go](../cmd/gotris/game.go), [piece.go](../cmd/gotris/piece.go) |
| Rotation, wall kicks, T-spins and points | [rotation.go](../cmd/gotris/rotation.go), [scoring.go](../cmd/gotris/scoring.go) |
| Playfield, previews and prompts | [draw.go](../cmd/gotris/draw.go), [hud.go](../cmd/gotris/hud.go) |
| Split-screen layout and match overlays | [versus_draw.go](../cmd/gotris/versus_draw.go) |
| Backgrounds and lettering | [sky.go](../cmd/gotris/sky.go), [font.go](../cmd/gotris/font.go) |
| Sound synthesis and playback | [sound.go](../cmd/gotris/sound.go) |

Gotris uses the standalone [Turbo Graphics](https://github.com/cliffom/turbo-graphics) module for drawing, keyboard input and gamepad input. Import it as `graphics "github.com/cliffom/turbo-graphics"`. Turbo Go is optional. Gotris calls Ebitengine directly to manage VSync on macOS and plays synthesized sound effects through Oto.

Gotris enables [application-controlled closing in Turbo Graphics v0.18.0](https://github.com/cliffom/turbo-graphics/blob/v0.18.0/docs/USER_GUIDE.md#confirm-before-quitting) with `WindowOptions.HandleClose`. The fixed update checks `in.CloseRequested()` before processing menus or gameplay. Escape and native close requests open the confirmation on Cancel. Only confirming Quit returns false to the window loop. Tests inject requests with `graphicstest.Sample{CloseRequested: true}`.

## Cached viewports

The title screen, Solo and versus share a single 1160×660 root canvas. [`newArcade`](../cmd/gotris/menu.go) creates the views once, routes input to the active screen and forces a full repaint after a screen change.

Each [menu gopher](../cmd/gotris/menu_draw.go) has a 104×108 view. The menu, Solo and versus screens share [cached sprites and animation timing](../cmd/gotris/gopher.go). The portraits blink at different intervals. Changing modes starts a short hop, with the second PvP gopher following three ticks later. Between menu changes, only portraits whose eyes or position changed since the last draw repaint their views.

[`newRenderer`](../cmd/gotris/draw.go) centers the original 900×612 solo layout at (130, 24) in the live window. The landscape fills the root canvas. The solo demos, render hashes and benchmarks still use a 900×612 root. The table and coordinates below refer to that original layout.

The 20 solo views use [`Canvas.View` in Turbo Graphics v0.18.0](https://github.com/cliffom/turbo-graphics/blob/v0.18.0/canvas.go#L88-L119). Each view starts at local (0, 0) and clips drawing to its bounds. View rectangles use the immediate parent's coordinates and exclude the right and bottom edges. Drawing calls such as `FillRectangle` include both endpoints.

| Region | Parent | Views | Pixels per view | Cell size |
| --- | --- | ---: | ---: | ---: |
| Game title | Screen | 1 | 220×50 | — |
| Gopher | Screen | 1 | 112×100 | — |
| Playfield frame | Screen | 1 | 300×580 | — |
| Playfield | Playfield frame | 1 | 280×560 | 28 |
| Help overlay | Playfield | 1 | 280×412 | — |
| Ready message | Playfield | 1 | 274×104 | — |
| Game result and menu | Playfield | 1 | 274×216 | — |
| Pause and Options | Playfield | 1 | 274×276 | — |
| Next panel | Screen | 1 | 212×416 | — |
| First Next piece | Next panel | 1 | 160×80 | 40 |
| Remaining Next pieces | Next panel | 5 | 96×48 | 24 |
| Hold panel | Screen | 1 | 212×108 | — |
| Held piece | Hold panel | 1 | 104×52 | 26 |
| Score panel | Screen | 1 | 212×232 | — |
| Pause and Menu buttons | Screen | 2 | 124×44 | — |

### Drawing order

1. [`backdrop`](../cmd/gotris/hud.go) paints the landscape on the screen. `drawTitle` draws the lettering, edge and shadow in the title view at (34, 16). The glitch scene also offsets cyan and red copies five pixels to either side.
2. In the glitch scene, [`corruptSky`](../cmd/gotris/sky.go) uses the title and playfield bounds to keep random tiles away from the lettering and board. It shifts scanlines across the entire screen, including the title, before drawing any panels.
3. The renderer draws the playfield frame, static panel artwork and the Menu button. [`drawFrame`](../cmd/gotris/draw.go) uses the panel palette and stepped corners. Its four strips per color stop at the inner edge of the ten-pixel border.
4. The foreground pass updates the dynamic panels and playfield, then draws any overlay last. A backdrop change requires a full foreground repaint because the landscape overwrites the shared pixels.

### Incremental updates

The [solo gopher](../cmd/gotris/portrait.go) sits at (88, 66) between the title and score. It saves the sky behind it after each scenery change, including any glitch effects. A blink, jump or tremble restores that patch and redraws just the portrait when the board is unchanged. During Pause, each portrait counts fixed updates separately from play time. The gophers lower their eyelids, breathe and show rising Zs. Resuming restores the frozen gameplay reactions.

The frame starts at screen pixel (300, 16). The field starts at (10, 10) inside the frame, so its origin is (310, 26) on screen. `drawField` places each visible tile at `(x*cell, y*cell)`. It clears the field after a message or on a full repaint. During play it redraws only changed tiles.

The Next and Hold panels each center their preview slots using the panel width. Moving a panel moves its heading and slots together. [`drawPreviews`](../cmd/gotris/hud.go) clears only changed four-column, two-row slots. The Hold heading can dim independently of the held piece.

The controls use [`drawButton`](../cmd/gotris/hud.go). The Menu button is part of the backdrop. The Pause button changes on pause, resume or game over. During Restart, Main Menu and Quit confirmations, both renderers hide the Resume hint by restoring the cached landscape beneath it. Connecting or disconnecting a controller invalidates the retained screen so the prompts update even while play is frozen.

Pause clears the playfield and all seven preview slots. Help is a page of the pause menu, so closing it restores the selection and keeps the pieces hidden. Resuming forces every slot to repaint, even when the queue is unchanged. The game state keeps the hidden pieces, timers and line-clear animation intact.

Resume restores the frozen boards and previews for 180 fixed updates. During those updates the arcade draws the countdown over the solo score or the center column in versus. Only the portraits and countdown animate. The next gameplay update receives fresh input and continues the suspended match.

The title, solo and versus screens share the [Options panel](../cmd/gotris/options.go). During play, changing Mute alone redraws only its ON or OFF badge. The [earlier Mute benchmarks](benchmarks/mute-redraw/README.md) cover the former in-game shortcut.

The score panel uses one view for its border, headings and values. [`drawScoreFrame`](../cmd/gotris/hud.go) draws the static parts with the backdrop. During play, `drawScore` clears only changed groups of values and scales long labels to fit.

The renderer centers each overlay inside the playfield. Help starts at (0, 74), Pause at (3, 142), the result panel at (3, 172) and Ready at (3, 228). Solo and versus share `drawResult` for the outcome and the two menu choices. Both versus boards show the same selection. A confirmation temporarily covers the current page, including Help. All views write directly into the board, so the renderer repaints the field before switching or dismissing an overlay.

The game presents the root screen with `AnimateFixed`, and the demo recorder and render tests read that same full canvas.

[`BenchmarkNewRenderer`](../cmd/gotris/benchmark_test.go) measures setup. `BenchmarkDrawTitle` and `BenchmarkDrawFrame` isolate the two decorations. The [title and frame comparison](benchmarks/title-frame/README.md) measures how drawing only the border affects all five scenery transitions. Earlier reports cover [preview panels and buttons](benchmarks/preview-panels/README.md), [scores and overlays](benchmarks/hud-viewports/README.md) and the [original eight views](benchmarks/graphics-v0.17.0/README.md).

### Versus viewports

`newVersusRenderer` splits one 1160×660 canvas into two 468-pixel player views and a 224-pixel center view. The sidebars mirror each other. Both sides use the solo game's nested field, overlay and preview views with the original 28-pixel board cells. The center view holds the logo, gophers, attack counts and shared controls. Pausing replaces the counters with a single 216×276 menu. Both boards apply the selected action once per tick. A single fixed loop presents the root canvas. Both boards share a sunset backdrop throughout the match.

Each [versus portrait](../cmd/gotris/portrait.go) uses the same reactions as Solo. The first flash of a clear starts a 900 ms celebration for that player, even if the attack cancels. Afterward the portrait checks the locked stack again. Both portraits fall asleep while paused, including on the Help page. Resuming starts the wake-up animation and countdown.

Each game owns its bag's random generator by value. In PvP, copying the initial game gives both players the same future shuffles without tying their drop timing together. VS CPU deals independently and redraws the computer's opening bag if its first shape matches the human's.

The computer evaluates reachable hard drops on copies of its board. It favors clears, few covered holes and an even surface. Easy limits rotations and skips Hold. Medium considers Hold and all orientations. Hard also evaluates the next drop with the Medium placement search, limiting the lookahead to one preview. Each [difficulty](../cmd/gotris/computer.go) sets the initial wait and time between actions. All plans produce ordinary controls, so gravity and incoming rows still affect the computer.

The [menu tests](../cmd/gotris/menu_test.go) exercise keyboard and controller navigation, screen transitions, difficulty and the CPU deal. The [versus tests](../cmd/gotris/versus_test.go) check simultaneous attacks and results, and compare retained frames with full repaints.

## Blocks, sprites and lettering

Solid blocks on the board and in the Next and Hold previews share the [block renderer](../cmd/gotris/draw.go). It draws six overlapping rectangles per block. The first two form the side edges. The remaining four draw the bottom lip, light center, colored face and ivory highlight. See the [v0.4.1 benchmarks](benchmarks/graphics-v0.4.1/README.md) for the effects of the library upgrade and the renderer change.

At startup the renderer draws each cached 5×7 glyph and 22×22 ghost outline on a small Turbo Graphics canvas. It calls `ClearTransparent` before each drawing and `Sprite` to save an independent copy. The title and dimmed Hold label cache only the characters they need.

[Turbo Graphics v0.11.1](https://github.com/cliffom/turbo-graphics/releases/tag/v0.11.1) processes fully visible, unflipped 2× draws in groups of four source pixels starting at a width of four. The existing 5×7 glyphs qualify in both `DrawSprite` and `DrawCanvas`. `BenchmarkLabel2x` measures the pause prompt lettering alone.

All seven pieces share one [dashed ivory ghost](gameplay.md#landing-outline) sprite. At startup, `newDashedGhost` uses a two-pixel [styled rectangle](https://github.com/cliffom/turbo-graphics/blob/v0.20.0/docs/USER_GUIDE.md) with the repeating mask `0x78` to draw three short dashes along each edge. `BenchmarkNewDashedGhost` measures that setup cost. The renderer draws the sprite at 1× in each landing cell. `BenchmarkDrawGhost` measures the four sprite draws alone and `BenchmarkMove` measures the whole move.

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
| 215 | Pause menu showing Options with Mute on |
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
