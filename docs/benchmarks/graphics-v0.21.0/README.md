# Bitmap lettering in Turbo Graphics v0.21.0

All 218 reference frames matched on each build. Each passed `make check`, `make check-render-hashes` and `go mod verify`. The [lettering tests](../../../cmd/gotris/font_test.go) also compare RGBA pixels against the original placement rules, including spaces and odd-width scores at scale changes.

| Median per operation | [v0.20.0](base.txt) | [v0.21.0 only](lib.txt) | [v0.21.0 styled](styled.txt) |
| --- | ---: | ---: | ---: |
| Font setup | 18,840 ns | 18,567 ns | 1,038.5 ns |
| Setup bytes | 44,763 | 44,763 | 2,152 |
| Setup allocations | 383 | 383 | 46 |
| 2× MAIN MENU label | 182.55 ns | 181.25 ns | 212.45 ns |
| Full score panel | 2,291.5 ns | 2,275 ns | 2,532 ns |
| Normal title | 4,967 ns | 4,926.5 ns | 4,879.5 ns |
| Glitch title | 8,075.5 ns | 8,130.5 ns | 8,063.5 ns |

Every draw measured zero bytes and zero allocations in all runs. The dependency upgrade alone moved all timing medians by less than 2%. Switching to a single bitmap face cut setup time by 94% and memory per setup by 95%. The label took 31.2 ns longer (+17%) and a full score redraw took 257 ns longer (+11%). Title timing ranges overlapped. The score benchmark includes formatting and three background fills. The title benchmarks exclude the full-screen glitch effects.

## Method

Build separate test binaries with `go test -c -o <binary> ./cmd/gotris` at `60f6151`, `7054942` and the typography migration. For the first two builds, add [the setup benchmark](setup_test.go.txt) as `cmd/gotris/setup_test.go` with a Go overlay. It reconstructs the nine startup fonts and reusable glitch canvas. The migrated benchmark builds one shared face from the glyph table. Both exclude the ghost sprite and versus renderer construction.

Run six rounds using each permutation of the three binaries once. These offscreen measurements used Go 1.27.5 on an Apple M4 Max running macOS arm64.

```sh
./binary -test.run '^$' -test.bench '^Benchmark(FontSetup|Label2x|DrawScore|DrawTitle)$' -test.benchmem -test.benchtime=200ms
```
