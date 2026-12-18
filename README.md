# Gotris

Gotris is a falling-block game written in Go with [Turbo Graphics](https://github.com/cliffom/turbo-go#first-drawing). Clear rows on a 10 × 20 board, hold a piece for later, and plan ahead with a six-piece preview. The scenery changes every ten levels.

![Gotris start screen with a sunset over the mountains](docs/images/gotris.png)

## Play

Install [Go](https://go.dev/dl/) 1.27.5 or newer, then run the game from the repository root.

```sh
go run ./cmd/gotris
```

Press **Enter** or **Start** on a controller to begin. Use **A** and **D** to move, **W** and **Z** to rotate, **S** to soft drop, and **Space** to hard drop. Press **C** to hold a piece or **H** for help.

## Build and test

```sh
go build -o bin/ ./cmd/gotris
go test ./...
```

## Documentation

- [Keyboard and controller controls, game rules and scoring](docs/gameplay.md)
- [Development, Turbo Go and visual regression tests](docs/development.md)
- [Benchmarks and performance measurements](docs/benchmarks/README.md)
