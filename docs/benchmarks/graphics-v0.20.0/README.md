# Styled outlines in Turbo Graphics v0.20.0

All 218 reference frames matched after the upgrade and again after switching to styled outlines. [TestStyledOutlines](../../../cmd/gotris/outline_test.go) checks the ghost and all four controller face buttons against the original strokes, including alpha and clipping.

| Median time | [v0.18.0](base.txt) | [v0.20.0 only](lib.txt) | [v0.20.0 styled](styled.txt) |
| --- | ---: | ---: | ---: |
| Create the ghost sprite | 1,007 ns | 929 ns | 822 ns |
| Draw four cached tiles | 699 ns | 711 ns | 708 ns |

Creating the sprite once at startup took 4,233 bytes and six allocations in all three builds. The styled rectangle reduced median setup time by 107 ns compared with paired strokes on v0.20.0. The cached draws remained allocation-free and their timing ranges overlapped.

## Method

Use Gotris at `c81a60f` with `BenchmarkNewDashedGhost` added for the baseline. Upgrade only Turbo Graphics for the second build. Apply the renderer changes for the third. Build a separate test binary for each with `go test -c -o <binary> ./cmd/gotris`.

Run each binary with the following flags, once per round for all six permutations of build order. These offscreen results used Go 1.27.5 on an Apple M4 Max running macOS arm64.

```sh
./binary -test.run '^$' -test.bench '^(BenchmarkNewDashedGhost|BenchmarkDrawGhost)$' -test.benchmem -test.benchtime=200ms
```
