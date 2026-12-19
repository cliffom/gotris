# Controller latency at 120 FPS with periodic redraw

**Periodic redraw kept polling near 120 Hz with no consistent latency penalty.** Both builds registered all 320 scripted 30 ms taps. Periodic redraw averaged 0.67 ms faster to presentation, with individual round differences ranging from 2.08 ms faster to 1.15 ms slower. Four pairs on one Mac give limited evidence for a speedup.

This follows up on the [window allocation profiles](../window-allocations/README.md) and [Turbo Graphics issue #15](https://github.com/cliffom/turbo-graphics/issues/15). It measures the software path from a scheduled press through Metal presentation. Physical controller, transport and panel delays fall outside this measurement.

## Scheduled press to Metal presentation

| Press | Renderer | Received | Mean to update | Mean to presentation | Median | p95 | p99 |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 30 ms | Stock | 320/320 | 16.36 ms | 23.65 ms | 23.58 ms | 31.30 ms | 34.28 ms |
| 30 ms | Periodic | 320/320 | 16.35 ms | 22.98 ms | 23.33 ms | 30.82 ms | 32.71 ms |
| 8 ms | Stock | 154/160 | 15.99 ms | 22.75 ms | 22.30 ms | 30.06 ms | 32.94 ms |
| 8 ms | Periodic | 156/160 | 16.20 ms | 22.96 ms | 23.29 ms | 30.88 ms | 33.34 ms |

For standard taps the mean time to the simulation update differed by less than 0.01 ms. Most of the observed difference came after drawing, where the average wait to presentation fell from 7.24 to 6.57 ms. The two builds received 152 of the same short pulses. On those matched inputs periodic redraw averaged 0.12 ms slower. The small difference in short-pulse hit counts does not establish improved detection.

| Round | First build | Mapped device | Stock mean, 30 ms | Periodic mean, 30 ms | Difference | Stock / periodic hits, 8 ms |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| 1 | Stock | Yes | 23.15 ms | 22.82 ms | −0.33 ms | 40 / 40 |
| 2 | Periodic | Yes | 23.18 ms | 21.10 ms | −2.08 ms | 37 / 38 |
| 3 | Stock | Yes | 23.25 ms | 24.40 ms | +1.15 ms | 39 / 39 |
| 4 | Periodic | No | 25.03 ms | 23.60 ms | −1.43 ms | 38 / 39 |

A device disconnected during the original fourth pair. Both original runs are preserved under [mixed-device](mixed-device/) and excluded. The fourth pair was repeated with no mapped device in either build. Considering just the first three pairs gives 23.19 ms stock and 22.77 ms periodic for the standard taps.

Stock averaged 119.91 polls/s and issued 6,444 window `DrawImage` calls. Periodic averaged 119.86 polls/s and issued 1,655 calls across 6,441 window draw callbacks, 74.3% fewer calls for this workload. These counts measure image submissions in Turbo Graphics. Both builds continued presenting through Metal. All sampled presses passed the action and redraw checks. Every matched presentation had a valid first timestamp.

## How the comparison works

On an Apple M4 Max running macOS arm64 and Go 1.27.5, two disposable builds used [Gotris bbc8c6d](https://github.com/cliffom/gotris/tree/bbc8c6d26db11a22ec71455ec504e692b082fe13), Turbo Graphics v0.11.1 and Ebitengine v2.10.7. Both used the same instrumentation, actual Gotris update and draw callbacks, 900 × 612 canvas, 60 Hz fixed simulation, `MaxFPS: 120` and the macOS controller policy with VSync off. The [periodic variant](https://github.com/cliffom/gotris/tree/bbc8c6d26db11a22ec71455ec504e692b082fe13/docs/benchmarks/window-allocations) repaints immediately for changes, a new target or a new viewport and skips at most three consecutive clean draws. The stock build submits the retained texture to Ebitengine on every draw.

Four paired rounds alternated build order. Both builds used the same schedule within each pair, offset by 0, 4, 2 and 6 ms across pairs. Each process ran for about 13.4 seconds, starting with a one-second warm-up. The [probe](display.go.txt) swept the press phase across a tick with left, right, rotate and hard drop, 80 presses lasting 30 ms and 40 pulses lasting 8 ms. It checked movement, turn and drop events, VSync state, a visible change in game state and a DrawImage call before the next poll for each sampled press. Sound events were checked without audio playback.

Both builds polled the gamepad when mapped. The [instrumentation](instrument.py) substituted scripted button states for the device readings before Turbo Graphics filtered the input. The [Metal observer](../controller/prepare_display.py) captured presentation timestamps. The analysis matches each changed draw to the first subsequent submission with a valid presentation timestamp. Only received presses enter latency statistics. An 8 ms pulse can fall entirely between two polls at 120 Hz.

## Data and reproduction

The [summary](summary.csv), [per-run timings](per-run.csv), [window counters](runs.csv), [individual taps](taps.csv) and [matched tap differences](pairs.csv) come from the raw logs in this folder. Differences are periodic minus stock. Matched rows require both builds to receive the same scheduled press. Percentiles use the sorted sample at zero-based index `floor(n × percentile)`, following the earlier Gotris probe.

To regenerate the CSVs from the compressed logs, run `python3 analyze.py` from this directory. To repeat the measurements on macOS with Go, Git and Python 3, run the [replay script](reproduce.sh) from the repository root. It builds both variants from the pinned revision in a temporary directory. Keep each window focused and the controller connection stable within each pair.

```sh
sh docs/benchmarks/periodic-input/reproduce.sh
```
