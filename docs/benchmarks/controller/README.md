# Controller support and input latency

Measured December 18, 2026 on an Apple M4 Max with 16 logical CPUs, macOS arm64, Go 1.27.5, Turbo Graphics v0.1.2, Ebitengine v2.10.7 and Oto v3.5.0. The previous build is `ac48442` and the controller build is `ca23201`. Both use the same 900 × 612 canvas and 20 ms audio buffer.

**Simulated taps reached presentation 9.12 ms sooner on average with VSync off.** All six controller replays averaged 60.00 updates per second, with two intervals over 25 ms in 7,200 updates. The main cost was more temporary allocation in the windowed loop. With sound on, cumulative Go allocations rose from 41.49 to 78.08 MiB per 20-second replay.

## Tap-to-display timing on macOS

The [display probe](display.go.txt) replayed 160 scheduled taps in the controller build. Each of four five-second blocks used the same 40 taps. VSync ran on, off, off, then on. Both modes kept the same extra controller polls and immediate handling of fresh presses. The [per-tap results](display.csv) show a mapped controller throughout.

| Time in milliseconds | VSync on | VSync off during controller play |
| --- | ---: | ---: |
| Mean wait for the next poll | 4.44 | 4.33 |
| Mean from poll to presentation | 17.53 | 8.52 |
| Mean from scheduled tap to presentation | 21.97 | 12.85 |
| Median | 21.78 | 12.39 |
| p95 | 25.93 | 22.63 |
| Longest | 28.56 | 29.91 |

The mean fell by **9.12 ms (41.5%)**. Most of the difference came after polling. The worst individual tap still took 29.91 ms, including an 18.64 ms wait for the next poll. Disabling VSync can also cause screen tearing.

| Mean from scheduled tap to presentation | VSync on | VSync off |
| --- | ---: | ---: |
| Left | 21.97 ms | 13.08 ms |
| Right | 22.87 ms | 14.02 ms |
| Rotate | 21.79 ms | 12.47 ms |
| Hard drop | 21.25 ms | 11.85 ms |

Each action contributed 20 samples per setting. The probe injected a button on the first callback at or after its scheduled time. It checked that the game redrew, then [matched the tap](display.py) to the first subsequent Metal submission with a nonzero presentation timestamp. Three VSync-on taps skipped an unpresented submission. The probe uses a [temporary copy of Ebitengine](prepare_display.py) and records no physical button presses. These estimates exclude controller firmware, Bluetooth transport and panel response. They also exclude audio playback.

## Windowed gameplay

| 20-second replay | Callbacks | p99 interval (ms) | Longest (ms) | Over 25 ms | p99 work (ms) | Total allocated (MiB) | Heap change (KiB) | GCs |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| [Previous build](native-before.txt) | 1,200 | 17.6609 | 23.1890 | 0 | 0.5683 | 41.43 | +336.0 | 7 |
| [Previous build, repeat](native-before-repeat.txt) | 1,200 | 17.6266 | 22.7062 | 0 | 0.4468 | 41.55 | +136.0 | 8 |
| [Current, regular polling](native-keyboard.txt) | 1,200 | 17.6810 | 20.2291 | 0 | 0.5491 | 41.56 | +232.8 | 7 |
| [Current, regular polling, repeat](native-keyboard-repeat.txt) | 1,200 | 17.6709 | 25.9311 | 2 | 0.6210 | 41.62 | +140.9 | 8 |
| [Controller, sound on](native-on.txt) | 2,400 | 17.6212 | 23.3636 | 0 | 0.5822 | 77.97 | +42.6 | 14 |
| [Controller, sound on, repeat](native-on-repeat.txt) | 2,398 | 17.6139 | 26.7093 | 1 | 0.4901 | 78.20 | +140.6 | 14 |
| [Controller, muted](native-muted.txt) | 2,397 | 17.5760 | 27.6028 | 1 | 0.5300 | 75.14 | +11.5 | 14 |
| [Controller, muted, repeat](native-muted-repeat.txt) | 2,397 | 17.6360 | 20.3937 | 0 | 0.5678 | 75.15 | +34.7 | 14 |
| [Controller, six toggles](native-toggle.txt) | 2,396 | 17.5811 | 24.1588 | 0 | 0.5218 | 76.63 | +128.4 | 14 |
| [Controller, six toggles, repeat](native-toggle-repeat.txt) | 2,398 | 17.6021 | 24.4936 | 0 | 0.6223 | 76.70 | +145.5 | 14 |

The [replay setup](prepare_native.py) reuses the [audio workload](../audio/native.go.txt). It measures 1,200 fixed updates after 240 warm-up updates. The same script starts, pauses, resumes, rotates, drops pieces, clears one to four lines, unlocks and changes backgrounds, then ends the game. To keep the work identical across builds, the script supplies actions on regular ticks. The display test above measures presses between ticks.

- **Previous build** uses the pre-controller loop with its regular 60 Hz limiter and VSync.
- **Current, regular polling** uses the new build with the display and extra poll paths disabled by the harness. The device remained connected, so this controls for the cost of reading the pad. It does not simulate unplugging it.
- **Controller** runs use the new polling and display paths. Each callback samples the mapped device. The script substitutes standard button snapshots for live gameplay input and verifies the mapped actions. Polling and pacing setup averaged 3.7–4.5 µs per callback, excluding sleep and engine work outside the callback.

Each run with sound enabled issued 32 playback calls. Muting during warm-up produced no plays. Six toggles produced 14 plays and three stop requests. All runs checked counts per clip. The toggles increased redraws from 225 to 228.

The second pass reversed run order. The [first regular-polling sample](interrupted-keyboard.txt) had a 33.9-second gap between updates. Its longest measured game work was 4.08 ms. We excluded it and reran that sample at the end. The table includes shorter stalls. Intervals measure time between updates, and work covers scripted actions, game logic, drawing and audio dispatch. Polling, waiting, presentation and audio worker execution are outside that work timer.

### Allocation cost

With sound on, the controller build averaged **41.59 MiB** allocated with regular polling and **78.08 MiB** with the controller pacing and VSync changes. The latter was 88.2% above the previous build's 41.49 MiB. The controller path ran about twice as many callbacks for the same 1,200 game updates and 225 redraws. The totals include the engine, window, audio worker and harness. This comparison changes both polling frequency and presentation, so it cannot isolate their individual allocation costs.

The two sound-on controller runs each recorded 14 garbage collections, including the forced collection at the end. Their live heap grew by an average of **91.6 KiB** after collection. All ten accepted runs had seven goroutines at both checkpoints. These short samples cannot establish long-term memory stability or measure GPU memory.

### Decision on controller polling

**Keep the extra poll between game updates and leave VSync off during focused controller play on macOS.** The sound-on replays allocated an additional 1.83 MiB per second compared with the previous build. This measures allocation volume, including memory the collector reclaimed. The controller runs sustained 60 updates per second. The separate display test measured a 9.12 ms improvement from disabling VSync at the same polling rate.

To isolate the cost of extra window callbacks, a [silent replay](alloc.go.txt) forced each polling rate with VSync off. Each phase ran 60 warm-up updates and 360 measured updates. The controller disconnected during phase 0, so the comparison uses phases 1 and 2, both with no mapped device. See the [raw counters, profile excerpts and reproduction steps](allocation-profile.txt).

| Six-second replay | 60 callbacks/s | 120 callbacks/s |
| --- | ---: | ---: |
| Window callbacks | 360 | 720 |
| Cumulative Go allocations | 8.77 MiB | 17.35 MiB |
| Bytes per callback | 25,553 | 25,264 |
| Garbage collections | 1 | 3 |
| Total time paused for collection | 0.152 ms | 0.308 ms |

Doubling the callbacks nearly doubled allocation volume, even with the controller disconnected. At both rates, about 61% of sampled bytes came from Ebitengine flushing graphics commands. About half of all sampled bytes passed through Metal's drawing path, which is part of that 61%. Gotris's isolated input processing allocated zero bytes per operation. The profile cannot quantify the additional cost of a connected device.

Reducing polling during play could make taps wait longer for the next sample. Slowing down only on menus or pause screens would save work there while leaving gameplay allocations unchanged. Separating polling from presentation would require a larger change to the window loop. Revisit these options if longer sessions show sustained heap growth, collection pauses that disrupt frame timing, or measurable battery drain.

## Offscreen work

Medians of six 300 ms samples per workload. Each group ran in the order before, current, current, before. See the raw [previous](micro-before.txt) and [controller](micro-current.txt) samples.

| Operation | Previous | Controller build |
| --- | ---: | ---: |
| Input with no mapped pad | — | 109.90 ns |
| Input with an idle pad | — | 110.25 ns |
| Input with left and down held | — | 113.45 ns |
| Gravity | 85.12 ns | 84.87 ns |
| Rotation and gravity | 121.45 ns | 119.50 ns |
| Hard drop into a four-row clear | 358.55 ns | 356.80 ns |
| Empty field | 50.46 µs | 51.76 µs |
| 16-row stack | 97.86 µs | 98.75 µs |
| Four-row clear animation | 88.42 µs | 89.03 µs |
| Score panel | 9.61 µs | 9.48 µs |
| 120-step gameplay replay | 278.66 µs | 290.17 µs |
| Generate all clips | 4.88 ms | 4.74 ms |
| Queue rotation | 19.13 ns | 18.98 ns |
| Queue drop and clear | 35.63 ns | 35.72 ns |

The [input benchmark](../../../cmd/gotris/controller_test.go) uses synthetic button snapshots. It includes controller selection, press detection, keyboard merging and repeat timers. It excludes OS polling, presentation and the display timer. All three input cases recorded **zero heap allocations**. Gameplay, foreground drawing and sound dispatch also stayed allocation-free. Startup synthesis used 13 allocations on both builds.

The median 120-step replay rose by 4.1%. The ranges overlapped (266–296 µs before and 261–298 µs after). This replay supplies game actions directly, so it cannot attribute that difference to the controller path.

The [isolated mute toggle](toggle.txt) took a median of 5.09 µs and allocated zero bytes per operation. It redraws the HUD button and drains the queue synchronously.

## Simulated hour

The [previous](soak-before.txt) and [controller](soak-current.txt) builds each forced a foreground repaint on every one of 216,000 fixed steps after 1,200 warm-up steps. Both kept one goroutine and recorded only the 12 forced garbage collections. This workload excludes the window, audio playback and device polling.

| Metric | Previous | Controller build |
| --- | ---: | ---: |
| Mean work per frame | 69.16 µs | 70.13 µs |
| Highest batch p99 | 103.0 µs | 98.3 µs |
| Slowest frame | 3.6894 ms | 0.9080 ms |
| Frames over 16.67 ms | 0 | 0 |
| Cumulative Go bytes allocated, including harness | 48,384 | 35,392 |
| Live Go heap change after collection | +14,248 B | +2,664 B |

## Standard pacing and audio checks

The [stock replay](../../../cmd/gotris/performance_test.go) bypasses the controller and sound worker. The windowed tests here use Ebitengine's default VSync setting. Uncapped removes the Gotris limiter. No interval exceeded 25 ms in these three runs.

| Run | Intervals | Mean updates/s | p99 interval (ms) | Longest (ms) | p99 work (ms) |
| --- | ---: | ---: | ---: | ---: | ---: |
| [Paced offscreen](paced.txt) | 3,600 | 60.00 | 17.6345 | 23.7806 | 0.3196 |
| [Paced window](native.txt) | 1,200 | 60.00 | 17.6246 | 24.4028 | 0.6833 |
| [Uncapped window](uncapped.txt) | 3,600 | 239.29 | 5.2387 | 15.0882 | 0.1586 |

The [silent macOS audio test](../audio/latency.go.txt) timed 30 rotation cues per buffer size on the controller build. It measures software timestamps from the playback request, excluding input polling and speaker latency. These times are separate from the display test.

| Buffer | Median to first mix | Median to buffer return | Longest to return |
| --- | ---: | ---: | ---: |
| [Oto default, 256 ms](latency-default.txt) | 24.32 ms | 280.29 ms | 303.05 ms |
| [Gotris, 20 ms](latency-20ms.txt) | 3.81 ms | 23.29 ms | 30.15 ms |

## Reproduction

From the repository root on macOS, run `sh docs/benchmarks/controller/run.sh` with a mapped gamepad connected and the same display settings. The [script](run.sh) prints a temporary results directory. It exports both commits, runs their tests, and builds the probes in disposable copies. The windowed tests open automatically and some play sounds. Leave each window focused and avoid pressing keys or resizing. Check playback counts, device availability and interruptions before comparing runs.

The microbenchmark table uses the middle pair of sorted samples. The simulated-hour mean averages the 12 equal-sized batches. The windowed and display percentiles use the sorted sample at zero-based index ⌊n × p⌋. Total allocated bytes and live heap changes are differences between the two memory checkpoints in each replay.
