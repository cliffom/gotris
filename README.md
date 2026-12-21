# ![Gotris](docs/images/gotris-banner.png)

[![Go checks](https://github.com/cliffom/gotris/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/cliffom/gotris/actions/workflows/check.yml)

Yet another implementation of Tetris in Go, written as a proof of concept and demo for [Turbo Graphics](https://github.com/cliffom/turbo-graphics#first-drawing).

## Play

Install [Go](https://go.dev/dl/) 1.27.5 or newer, then run the game from the repository root.

```sh
go run ./cmd/gotris
```

Press **Enter** or **Start** on a controller to begin. Use **A** and **D** to move, **W** and **Z** to rotate, **S** to soft drop, and **Space** to hard drop. Press **C** to hold a piece or **H** for help.

The [dashed ivory outline](docs/gameplay.md#landing-outline) shows where a hard drop will land.

![Gotris gameplay showing the sunset turn to moonlight at level 4 and a four-row perfect clear](docs/images/gotris-gameplay.gif)

[Watch the 13-second demo with sound (MP4)](docs/videos/gotris-gameplay.mp4)

## Make commands

Run `make` from the repository root to see commands grouped by task. Use `make check` before committing and `make refresh` after reviewing intentional visual changes.

| Command | Action |
| --- | --- |
| `make` or `make help` | List all available targets and what they do |
| `make build` | Build Gotris in `bin/` |
| `make run` | Launch the game from source |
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
- [Drawing the playfield, previews, score and overlays with Turbo Graphics viewports](docs/development.md#cached-viewports)
- [Benchmarks and performance measurements](docs/benchmarks/README.md)
