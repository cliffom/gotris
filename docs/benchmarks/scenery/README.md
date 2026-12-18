# Background changes and the 1-Up chime

Both windowed runs averaged **60.00 FPS**. The slowest of five background changes took **4.25 ms** of game work within a 16.67 ms frame budget. The update that started the chime took **0.12 ms**. No update interval exceeded 25 ms in either run.

Measured December 17, 2026 on an Apple M4 Max with Go 1.27.5, macOS arm64, Turbo Graphics v0.1.2 and a 900 × 612 canvas. The chime build uses Oto v3.5.0.

## Ordinary gameplay

The table shows median microseconds per operation across six 300 ms samples per build. The three builds ran sequentially in all six possible orders. Every workload reported zero heap allocations.

| Workload | [Original sunset](before.txt) `a86976b` | [Five backgrounds](skies.txt) `d69a418` | [With chime](current.txt) `f69d4eb` |
| --- | ---: | ---: | ---: |
| Empty field | 47.59 | 48.68 | 47.84 |
| 16-row stack | 94.99 | 96.51 | 95.34 |
| Four-row clear | 85.75 | 86.78 | 85.89 |
| Score panel | 9.60 | 10.01 | 10.02 |
| 120-step replay | 261.89 | 264.71 | 265.88 |

The median replay grew by 3.99 µs (1.5%) from the original build to the chime build. The sample ranges overlapped. These benchmarks reuse an already painted background and skip keyboard polling, scene changes and audio. They measure the ordinary rendering and gameplay paths.

## Cost of the effects

The [offscreen benchmarks](effects.txt) used five 300 ms samples per case. Each switch repainted the entire canvas with an eight-row stack. The last column gives the single observed windowed update for each destination, including the ordinary replay step and an extra update to switch scenes.

| Destination | Offscreen median | Bytes / allocations per switch | Windowed game work |
| --- | ---: | ---: | ---: |
| Moonlight | 0.571 ms | 16 / 1 | 2.906 ms |
| Northern lights | 0.824 ms | 16 / 1 | 4.245 ms |
| Sunrise | 0.574 ms | 16 / 1 | 2.401 ms |
| Arcade glitch | 0.951 ms | 32 / 2 | 3.800 ms |
| Sunset | 0.558 ms | 16 / 1 | 2.737 ms |

Checking an idle keyboard snapshot took 87.5 ns before unlocking and 2.0 ns afterward, with zero allocations. Generating the 520 ms chime took 0.283 ms and one 56 KiB allocation. This measures sample generation alone. The game initializes the audio device, synthesizes the sound and plays it in a separate goroutine once per session.

## Windowed frame pacing

Each build ran once for 1,200 updates after 240 warm-up steps. The baseline used the standard native replay. The chime run also checked the shortcut each update, simulated the unlock on steps 291–300 and switched backgrounds on steps 635, 755, 875, 995 and 1115. The selected scene persisted across replay resets.

| Metric | [Original sunset](native-before.txt) | [Five switches and one chime](native-current.txt) |
| --- | ---: | ---: |
| Mean FPS | 60.00 | 60.00 |
| p99 update interval | 17.569 ms | 17.653 ms |
| Longest interval | 19.179 ms | 19.229 ms |
| Intervals over 25 ms | 0 | 0 |
| p99 game work | 0.445 ms | 0.691 ms |
| Longest game work | 0.854 ms | 4.245 ms |
| Go bytes allocated | 31,756,976 | 31,961,944 |
| Goroutines at start and end | 4 → 4 | 4 → 6 |

During the 60 updates starting at unlock, the longest interval was 17.553 ms and the most game work took 0.245 ms. Intervals measure time between callbacks. Game work excludes waiting and presentation. These short runs cannot establish physical display timing or long-term memory behavior.

## Reproduction

Run the first command at each of the three revisions for ordinary gameplay. The second uses the [effect benchmarks](../../../cmd/gotris/effects_test.go) added with this report. Both run without a window or audio device. The commands below use the original revisions. For the current checkout, append `./cmd/gotris` to each command.

```sh
go test -run '^$' -bench '^Benchmark(Draw|Gameplay|DrawScore)$' -benchmem -benchtime=300ms -count=6
go test -run '^$' -bench '^Benchmark(SkyChange|ChimePCM|Shortcut)$' -benchmem -benchtime=300ms -count=5
```

For the original interleaving, run one sample at a time in the build orders ABC, CBA, BCA, ACB, CAB and BAC, where A, B and C are the table columns from left to right.

For the windowed baseline, follow the [native replay instructions](../README.md#repeat-the-measurements) at `a86976b`. To repeat the chime run from the repository root, apply the [temporary instrumentation](native.patch) to a copy of the measured revision. Keep the window focused. It plays the chime once.

```sh
dir=$(mktemp -d)
git archive f69d4eb -- '*.go' go.mod go.sum testdata | tar -x -C "$dir"
(cd "$dir" && git apply --unidiff-zero -) < docs/benchmarks/scenery/native.patch
(cd "$dir" && go test -c -o gotris.test && GOTRIS_PERF=native ./gotris.test)
```
