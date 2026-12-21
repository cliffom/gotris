# Redrawing Mute with an overlay open

When only the sound setting changes, Gotris redraws the Mute button and, if Help is visible, the action beside the M key. The [retained renderer](../../development.md#incremental-updates) leaves the playfield and the rest of the overlay untouched. Median offscreen time per toggle fell from 38.65 µs to 2.29 µs during Pause and from 91.87 µs to 2.48 µs during Help.

## Measurements

[`BenchmarkMuteFrame`](../../../cmd/gotris/benchmark_test.go) alternates Mute and Unmute. Each operation includes a game update, comparison with the last drawn state and rendering. A zero time step keeps gravity from moving the piece during active play. The renderer and the first complete frame are set up before timing. The older `BenchmarkMuteButton` measures the panel update alone and excludes the playfield and overlay work.

| State when toggling sound | [Before](before.txt) ns/op | [After](after.txt) ns/op | Change |
| --- | ---: | ---: | ---: |
| Playing | 3,513.5 | 2,321.5 | −33.93% |
| Paused | 38,654.5 | 2,293 | −94.07% |
| Help | 91,867.5 | 2,478.5 | −97.30% |
| Help over Pause | 91,617 | 2,489.5 | −97.28% |
| Ready | 23,849.5 | 2,288.5 | −90.40% |
| Game over | 37,424.5 | 2,312 | −93.82% |

Without a sound toggle, a horizontal move went from 3,500 to 3,446 ns (−1.54%) and the 120-step gameplay replay went from 172,582.5 to 174,155 ns (+0.91%). Sample ranges overlapped for both workloads. All eight benchmarks allocated zero bytes per operation on both builds.

The results are medians of six 300 ms samples per build on an Apple M4 Max with Go 1.27.5 and Turbo Graphics v0.17.0 on macOS arm64. These tests exclude audio playback, input polling and window presentation.

## Correctness

[`TestMuteOnlyRedraw`](../../../cmd/gotris/draw_test.go) compares both directions of the toggle with a full repaint in every state above. It marks the exposed field and the center of the overlay to catch redundant redraws, checks the next idle frame and verifies zero allocations. `TestIncrementalDraw` covers simultaneous movement, overlay and scenery changes, plus a hard drop and Mute on separate ticks before one draw. All 218 existing reference frames matched.

## Reproduction

For the baseline, copy `muteFrameCases` and `BenchmarkMuteFrame` from [benchmark_test.go](../../../cmd/gotris/benchmark_test.go) into the same file at `823c1df`. Run the following from each build's repository root.

```sh
make check-render-hashes
go test -run '^$' -bench '^Benchmark(MuteFrame|Gameplay|Move)$' -benchmem -benchtime=300ms -count=6 ./cmd/gotris
```

For the interleaved measurements above, compile each build with `go test -c -o <binary> ./cmd/gotris`. Run each binary once per round for six rounds, alternating which runs first. Pass `-test.run='^$'`, `-test.bench='^Benchmark(MuteFrame|Gameplay|Move)$'`, `-test.benchmem` and `-test.benchtime=300ms` to each binary.
