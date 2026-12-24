# Gotris benchmarks

The [v0.21.0 typography comparison](graphics-v0.21.0/README.md) covers font setup, 2× labels, scores and both title variants across three builds.

The [v0.20.0 styled outline comparison](graphics-v0.20.0/README.md) separates ghost sprite creation from cached draws across three builds.

The [Mute redraw comparison](mute-redraw/README.md) measures a sound toggle from game update through drawing, including Help over Pause. It also checks ordinary movement and gameplay with no sound toggle.

The [title and frame comparison](title-frame/README.md) separates the cost of adding two cached views from the savings of painting only the playfield border. It covers renderer setup, title lettering, the frame, all five scenery transitions and a gameplay replay.

The [preview panel and button comparison](preview-panels/README.md) measures the move from eleven to fifteen cached views. It covers nested Next and Hold slots, toggling Mute and repainting the backdrop with the Help button.

The [score and overlay comparison](hud-viewports/README.md) measures the cost of extending the renderer from eight to eleven cached views, including two nested playfield views for Help and game-state messages.

The [v0.17.0 viewport comparison](graphics-v0.17.0/README.md) separates the dependency upgrade from the switch to cached playfield and preview views. It also measures renderer setup and repainting all seven preview slots.

The [v0.16.0 rendering comparison](graphics-v0.16.0/README.md) covers the upgrade from v0.11.2, a custom fill experiment with the 5×7 font and possible uses for the new drawing APIs.

The [v0.11.2 release comparison](graphics-v0.11.2/README.md) measures window allocations and controller latency against v0.11.1 using both published releases.

The [controller latency comparison](periodic-input/README.md) measures scheduled gamepad presses through Metal presentation at 120 FPS with stock Turbo Graphics v0.11.1 and periodic redraw.

The [window allocation profiles](window-allocations/README.md) compare 60 and 120 FPS with both macOS VSync settings and test two ways to reduce drawing work while polling input at 120 Hz.

The [v0.11.1 rendering comparison](graphics-v0.11.1/README.md) measures 2× lettering, ghost tiles and gameplay, plus a trial of cached 1× blocks.

The [v0.11.0 report](graphics-v0.11.0/README.md) covers the move to 60 Hz fixed updates and a 120 FPS window cap. The [earlier clock comparison](animate-fixed/README.md) measured `AnimateFixed` on v0.9.2 without a window cap.

The [standalone Turbo Graphics v0.9.2 report](graphics-v0.9.2/README.md) compares the migration with the v0.6.0 working tree and a fresh run of v0.5.1. For a quick local check, see [offscreen benchmarks](../development.md#performance).

Earlier reports cover [ghost sprites in v0.5.1](graphics-v0.5.1/README.md), [p99 game work in v0.5.0](graphics-v0.5.0/README.md), [block rendering in v0.4.1](graphics-v0.4.1/README.md), [glitch lettering and p99 game work in v0.4.0](graphics-v0.4.0/README.md), [procedural sprites in v0.3.0](graphics-v0.3.0/README.md) and [the original sprite cache in v0.2.1](graphics-v0.2.1/README.md).

## Run the full suite

Run `make bench-all` from the repository root with Bash installed. Allow a few minutes and keep each window focused without resizing it until it closes automatically.

| Stage | Workload |
| --- | --- |
| `make bench` | Run the Go benchmarks once with timing and allocation statistics |
| `soak` | Simulate an hour of gameplay with 216,000 forced redraws at full speed |
| `paced` | Measure 3,600 offscreen update intervals at 60 Hz |
| `uncapped` | Measure 3,600 windowed intervals at the backend rate |
| `native` | Measure 1,200 windowed intervals with the original Gotris 60 Hz clock |
| `fixed` | Measure 1,200 update intervals with the game's 60 Hz simulation and 120 FPS window cap |

The stages run sequentially and print results to the terminal. The replay modes share a temporary test binary and each runs in a fresh process. Make stops on the first failure and removes the binary on exit. The original clock is retained only for benchmark comparisons. On macOS, run the separate [controller replay](graphics-v0.11.0/README.md#reproduction) to measure the VSync-off policy.

## Compare saved runs

After two successful `make bench-all` runs, compare the latest pair from the repository root.

```sh
make bench-compare
```

The command selects the two newest completed reports by the UTC timestamps in their filenames. It prints the comparison table, saves it to `benchmark-results/compare-<previous>-<latest>.log`, and prints the path. Each name includes both runs' timestamps and process IDs. Comparing the same pair again updates its log. Comparisons of other pairs stay intact.

The table shows each Go benchmark's time per operation and any changes in bytes or allocations per operation. It also compares mean redraw time in the stress test, frame intervals and work times in each replay, and memory use. Allocated bytes count from the first memory checkpoint after warm-up to the last.

Change is relative to the previous run. A negative percentage means the value fell. `=` means unchanged, and `~0%` means a change smaller than 0.01%. When the previous value was zero, the table shows the absolute increase. Repeat runs under the same conditions before drawing conclusions from small differences.

### Report files

`make bench-all` saves a copy of the output in `benchmark-results/` and prints its path when the suite finishes. Each filename includes the UTC start time and process ID. The report records the Git revision and Go version. A `-dirty` suffix on the revision means tracked files had local changes.

Completed reports end in `.txt`. Incomplete runs keep the `.txt.partial` suffix and include any errors printed by the benchmark commands. Git ignores this directory, and `make clean` leaves it intact.

From the repository root, compare the gameplay benchmark, final stress-test memory counters and replay timings across completed runs.

```sh
grep -H '^BenchmarkGameplay' benchmark-results/*.txt
grep -H '^frame=216000 ' benchmark-results/*.txt
awk '/^== / { mode = $2 } /^all cadence / { print FILENAME, mode, $0 }' benchmark-results/*.txt
```

For a closer look at two runs, pass their paths to `diff -u` or use `benchstat` for the Go benchmark rows.

## Original baseline

Measured December 17, 2026 on an Apple M4 Max with 16 logical CPUs and 48 GiB RAM. Go 1.27.5 on macOS arm64, Turbo Graphics v0.1.0, 900 × 612 canvas. The starting point was `1f25f57`. The uncapped measurements precede the 60 FPS limiter.

The measurements below preserve the original baseline. Later comparisons cover [incremental rendering](render/README.md), [score formatting](score/README.md), [the code review refactor](refactor/README.md), [Turbo Graphics v0.1.1](graphics-v0.1.1/README.md), [Turbo Graphics v0.1.2](graphics-v0.1.2/README.md), the [six-piece preview queue](preview-queue/README.md), [background changes and the unlock chime](scenery/README.md), [gameplay sound effects and audio latency](audio/README.md), the [mute shortcut and button](mute/README.md), and [controller support and input latency](controller/README.md).

## Repeat the measurements

Run these commands from the repository root with other busy applications closed and the same display settings. Run one benchmark at a time. The native tests open a window. Keep it focused and avoid resizing it until it closes automatically.

```sh
go test -run '^$' -bench . -benchmem -benchtime=1s -count=5 ./cmd/gotris > /tmp/gotris-micro.txt
go test -c -o /tmp/gotris.test ./cmd/gotris
GOTRIS_PERF=soak /tmp/gotris.test
GOTRIS_PERF=paced /tmp/gotris.test
GOTRIS_PERF=uncapped /tmp/gotris.test
GOTRIS_PERF=native /tmp/gotris.test
```

For revisions that predate the move to `cmd/gotris`, use `.` as the package path. The comparison scripts export the older revisions with their original directory layout and require the referenced commits in the local Git history.

Compare medians against [micro.txt](micro.txt), or use `benchstat docs/benchmarks/micro.txt /tmp/gotris-micro.txt` if installed. Reported durations include a game-state copy for each update. The draw tests reuse a canvas with the background already painted. They exclude the window and GPU.

| Operation | Median time | Bytes per operation | Allocations |
| --- | ---: | ---: | ---: |
| Gravity step | 116.3 ns | 0 | 0 |
| Clockwise turn and gravity | 152.7 ns | 0 | 0 |
| Hard drop into a four-row clear | 417.8 ns | 0 | 0 |
| Redraw with no settled blocks | 62.19 µs | 15,098 | 1,510 |
| Redraw with 16 filled rows and an open column | 120.90 µs | 32,389 | 3,238 |
| Redraw halfway through a four-row clear | 108.62 µs | 28,362 | 2,836 |

## Stress run

The [offscreen run](soak.txt) replayed 216,000 fixed steps, equivalent to one hour of game time, as fast as possible. Each 120-step cycle moves and rotates a piece, drops it, clears four rows and uses Hold. Every step forces a redraw. After 1,200 warm-up steps, the runner collects twelve batches of 18,000 frames. It samples retained memory after forced garbage collection between batches, outside frame timing.

- Average work was 0.087 ms per frame. The first and last batch medians were both 0.0847 ms. Batch p99 ranged from 0.134 to 0.165 ms. The slowest frame took 6.42 ms. None exceeded 16.67 ms.
- Live Go heap rose from 3,952,488 to 3,985,024 bytes, about 32 KiB, while total allocations rose by 4.79 GB. Goroutines stayed at one. A separate sampled heap comparison attributed the observed retained growth to Go garbage collector workers. Rectangle drawing and its uniform colors accounted for over 99% of sampled allocation volume.
- This test stresses Go allocations and game logic. It does not exercise native texture uploads, physical display timing or hours of real-time platform activity.

## Frame pacing

The limiter schedules frames 1/60 second apart using a monotonic clock. Drawing and display synchronization use part of that interval. If an entire frame is missed, the clock schedules the next frame from the current time. Gameplay uses elapsed time, capped at 100 ms after a stall.

The replay uses fixed simulation steps for comparable work across runs. After 240 warm-up frames, it measures intervals in groups of 600 and redraws only when needed. The `paced` run measures the limiter offscreen. The `native` and `uncapped` runs use Turbo's window loop with and without the limiter. Only those two need window focus.

Cadence measures elapsed time between starts of game updates, including any waiting. Work measures the replay, update and any canvas drawing. It excludes window processing, input polling and GPU presentation. These measurements cannot tell exactly when pixels reached the display.

| Run | Intervals | Mean FPS | Mean interval | p95 | p99 | Longest | p99 work |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| [Uncapped window](uncapped.txt) | 3,600 | 239.23 | 4.180 ms | 4.956 ms | 5.334 ms | 11.769 ms | 0.454 ms |
| [Paced offscreen](paced.txt) | 3,600 | 60.00 | 16.667 ms | 17.346 ms | 17.610 ms | 19.235 ms | 0.948 ms |
| [Paced window](native.txt) | 1,200 | 60.00 | 16.667 ms | 17.459 ms | 17.654 ms | 18.393 ms | 0.909 ms |

The paced window ran for 20 measured seconds after two longer attempts timed out. It redrew 330 times. Live Go heap grew by 6,160 bytes after collection and the goroutine count stayed at four. Once per second after warm-up, `ps -p PID -o rss=` reported 124.1–126.7 MiB of resident memory. This short sample is insufficient to rule out slow native or GPU leaks.

For future comparisons, check each group for increasing p99 work, growing post-collection heap or extra goroutines. Small scheduling variations put 597 of the 1,200 window intervals above 1/60 second. No interval exceeded 25 ms (1.5 frame budgets). Track that count alongside p99 cadence to distinguish larger stalls from ordinary timer jitter. Discard runs interrupted by loss of focus.
