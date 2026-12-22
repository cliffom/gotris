# ![Gotris](docs/images/gotris-banner.png)

[![Go checks](https://github.com/cliffom/gotris/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/cliffom/gotris/actions/workflows/check.yml)

Gotris is a falling-block puzzle game written in Go as a technology demonstration for [Turbo Graphics](https://github.com/cliffom/turbo-graphics#first-drawing). It showcases real-time rendering, animation, audio, controller input and local multiplayer.

## Download

Download a prebuilt game from the [latest release](https://github.com/cliffom/gotris/releases/latest). Choose `amd64` for an Intel or AMD PC and `arm64` for an Arm PC. The Mac download includes both architectures.

| Platform | Archive | Launch |
| --- | --- | --- |
| macOS | `macos-universal.zip` | Unzip and open **Gotris.app** |
| Windows | `windows-amd64.zip` or `windows-arm64.zip` | Extract and run **Gotris.exe** |
| Linux | `linux-amd64.tar.gz` or `linux-arm64.tar.gz` | Extract and run `./gotris` in the extracted directory |

The original v0.1.0 Mac download is ad hoc signed and unnotarized. New releases use [Developer ID signing and Apple notarization](docs/macos-signing.md). Windows builds remain unsigned. Your OS may warn on first launch. Each release includes `SHA256SUMS` for the archives. Linux users can [install the application menu icon](docs/development.md#linux-launcher).

## Play

To run from source, install [Go](https://go.dev/dl/) 1.27.5 or newer and run the game from the repository root.

```sh
go run ./cmd/gotris
```

Choose **Solo**, **PvP** (two local players) or **VS CPU** with **← / →**. On VS CPU, use **↑ / ↓** to pick **Easy**, **Medium** or **Hard**. Press **Enter** or controller **Start** to play.

![Gotris mode selection](docs/images/gotris.png)

Use **A** and **D** to move, **W** and **Z** to rotate, **S** to soft drop, and **Space** to hard drop. Press **C** to hold a piece.

Press **P** or controller **Start** to pause. Pause hides the boards, held pieces and upcoming pieces. Choose **Resume**, **Options**, **Help**, **Restart** or **Main Menu**. To mute sound, open **Options** from Pause or press **O** on the title screen.

When you resume, the gophers wake up during a **3, 2, 1** countdown. You can see the boards and previews while the pieces and the CPU stay frozen.

**Restart** keeps the same mode, difficulty and sound setting. **Main Menu** returns to mode selection. During play, both ask for confirmation with **Cancel** selected by default. Press **R** or the top face button to open the Main Menu confirmation directly.

After game over, use **↑ / ↓** or the D-pad to choose **Restart** or **Main Menu**. Press **Enter** or the bottom face button to act immediately. **Restart** is selected by default.

To quit, press **Esc**, close the window or use the right face button on the title screen. Choose **Quit** to confirm. **Cancel** is selected by default.

Connect a [controller](docs/gameplay.md#controls) at any time. The menu shows which player it controls, and **Pause → Help** shows the buttons alongside the keyboard shortcuts.

The [dashed ivory outline](docs/gameplay.md#landing-outline) shows where a hard drop will land.

![Gotris gameplay showing the sunset turn to moonlight at level 4 and a four-row perfect clear](docs/images/gotris-gameplay.gif)

[Watch the 13-second demo with sound (MP4)](docs/videos/gotris-gameplay.mp4)

## Split-screen versus

Run `make cpu` to preselect VS CPU or `make versus` to preselect PvP. Without Make, use `go run ./cmd/gotris -cpu` or `go run ./cmd/gotris -versus`.

Local players get the same sequence of pieces. The computer gets a separate shuffle and a different opening piece. Clear multiple rows to send garbage across. The last player standing wins. See the [versus controls and difficulty levels](docs/gameplay.md#split-screen-versus).

![Player 1 facing the computer with two incoming rows on the right](docs/images/gotris-versus.png)

## Artwork credits and trademarks

The [Go Gopher](https://go.dev/blog/gopher) was designed by Renee French and is licensed under [Creative Commons Attribution 4.0 International](https://creativecommons.org/licenses/by/4.0/). Gotris uses AI-generated pixel art based on that design, with new colors, expressions and animations. The blue gopher also appears in the app icon.

Google and the Go project do not sponsor or endorse Gotris.

Gotris is an independent technology demonstration developed to showcase Turbo Graphics. It is not affiliated with, sponsored by, endorsed by, or licensed by The Tetris Company or Tetris Holding, LLC. Tetris is a trademark of Tetris Holding, LLC.

See [NOTICE](NOTICE) for details. Artwork credits are also available under **Options → Credits** on the title screen.

## Make commands

Run `make` from the repository root to see commands grouped by task. Use `make check` before committing and `make refresh` after reviewing intentional visual changes.

| Command | Action |
| --- | --- |
| `make` or `make help` | List all available targets and what they do |
| `make build` | Build Gotris in `bin/` |
| `make run` | Launch the game from source |
| `make versus` | Play a local two-player match |
| `make cpu` | Play against the computer |
| `make clean` | Remove the Gotris binaries from `bin/` |
| `make check` | Run all tests, check Go formatting and module files, and run `go vet` |
| `make test` | Run all Go tests |
| `make check-render-hashes` | [Compare rendered frames with the saved hashes](docs/development.md#checking-a-turbo-graphics-upgrade) |
| `make refresh` | Regenerate the render hashes and both gameplay demos (requires FFmpeg) |
| `make update-render-hashes` | Regenerate the [render hashes](docs/development.md#checking-a-turbo-graphics-upgrade) after an intentional visual change |
| `make demo` | [Regenerate the gameplay GIF and MP4](docs/development.md#regenerate-the-gameplay-demo) with FFmpeg |
| `make bench` | Run the offscreen benchmarks and report timing and memory allocations |
| `make bench-all` | Run the full suite, including three windowed replays, and [save results](docs/benchmarks/README.md#compare-saved-runs) in `benchmark-results/` |
| `make bench-compare` | Compare the two most recent completed `bench-all` runs and save the table in `benchmark-results/` |

## Documentation

- [Keyboard and controller controls, game rules and scoring](docs/gameplay.md)
- [Development, Turbo Go and visual regression tests](docs/development.md)
- [Drawing the title, playfield frame and HUD with Turbo Graphics viewports](docs/development.md#cached-viewports)
- [Benchmarks and performance measurements](docs/benchmarks/README.md)
