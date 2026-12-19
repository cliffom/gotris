# Gotris window allocations at 60 and 120 FPS

**Raising the window cap from 60 to 120 FPS increased Go allocation volume by about 96% with both VSync policies.** With VSync on, 58.4% of the extra bytes came through Ebitengine's Metal backend and 39.4% through its macOS window and UI code. Redrawing at least every fourth window frame saved **17.9–18.5%** at the higher cap and kept polling near 120 Hz. [Turbo Graphics issue #15](https://github.com/cliffom/turbo-graphics/issues/15) tracks this experiment.

Measured on an Apple M4 Max, macOS arm64, Go 1.27.5, [Gotris ae65898](https://github.com/cliffom/gotris/commit/ae65898ebb37e283c865c0a62ed96fe3aefa0ff1), Turbo Graphics v0.11.1, Ebitengine v2.10.7 and purego v0.11.3. All changes to the loop and dependencies were confined to a disposable profiling build.

## Same replay, different window caps

The 900 × 612 window ran the same 60 Hz simulation for 240 warm-up ticks and 1,200 measured ticks, about 20 seconds per run. Each link opens a raw log. The controller policy disables VSync on macOS. No physical gamepad was mapped, and the scripted replay excludes audio and live gameplay input mapping. The window still polls controls.

| MaxFPS | VSync | Window draws | Texture uploads | Allocated | Go allocations | MiB/s |
| ---: | --- | ---: | ---: | ---: | ---: | ---: |
| [60](60-on-full.log) | On | 1,200 | 280 | 30.28 MiB | 1,182,902 | 1.52 |
| [120](120-on-full.log) | On | 2,398 | 280 | 59.21 MiB | 2,312,011 | 2.96 |
| [60](60-off-full.log) | Off | 1,200 | 280 | 29.31 MiB | 1,153,136 | 1.47 |
| [120](120-off-full.log) | Off | 2,398 | 280 | 57.31 MiB | 2,252,734 | 2.87 |

All four runs made 330 game redraw decisions and took zero catch-up ticks. The upload counter measures actual calls to the retained texture's `WritePixels`, independently of the game's redraw count. Each extra window draw cost about 25,322 bytes and 942 allocations with VSync on, or 24,501 bytes and 918 allocations with VSync off. These are marginal estimates from the difference between runs.

The [60 FPS](60-on-control.log) and [120 FPS](120-on-control.log) controls repeated the VSync-on comparison in reverse order with default Go memory profiling. Totals of 30.24 and 59.03 MiB were within 0.4% of the full profiles. These measurements describe Go heap traffic. They do not measure native Metal memory, retained heap growth, CPU cost or input latency.

## Source of the extra bytes

[Turbo Graphics window.Draw](https://github.com/cliffom/turbo-graphics/blob/v0.11.1/window.go) skips texture uploads on clean frames but still calls `screen.DrawImage` on every draw. Ebitengine processes graphics commands on another thread. Looking only at synchronous allocations inside Turbo Graphics misses that work.

| Nearest library subsystem | VSync on, extra MiB | Share | VSync off, extra MiB | Share |
| --- | ---: | ---: | ---: | ---: |
| Ebitengine Metal driver, including mtl and ca | 16.89 | 58.4% | 16.32 | 58.3% |
| Ebitengine Cocoa, GLFW and UI | 11.40 | 39.4% | 11.03 | 39.4% |
| Other Ebitengine | 0.65 | 2.2% | 0.52 | 1.9% |
| Remaining runtime and callback stacks | −0.01 | −0.04% | 0.13 | 0.5% |

These rows count each stack once. On the VSync-on run, an overlapping 83.9% of the extra bytes passed through purego, including 72.1% through `objc.ID.Send`. Metal's `DrawTriangles` accounts for 49.4% of the increase. The largest individual Ebitengine sites include fragment texture binding, Cocoa autorelease pool construction and release, viewport setup and uniform layout conversion. See the [stack breakdown](breakdown.txt) and [analysis script](analyze.py).

## Can Turbo Graphics reduce the cost?

Two experiments in a vendored scratch copy changed only the window renderer. Both disabled automatic offscreen clearing, cleared and repainted when the canvas changed, and forced a repaint if the target image or viewport changed. The counter in the logs records every window Draw callback, even if the prototype returned before submitting an image.

| 120 FPS variant | VSync | Polls | Go allocation | Reduction | p99 tick interval | Gaps over 25 ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| [Stock](120-on-full.log) | On | 2,398 | 59.21 MiB | 0.0% | 17.37 ms | 0 |
| [Stock](120-off-full.log) | Off | 2,398 | 57.31 MiB | 0.0% | 17.46 ms | 0 |
| [Skip all clean draws](120-on-retained.log) | On | 1,689 | 26.10 MiB | 55.9% | 27.96 ms | 70 |
| [Skip all clean draws](120-off-retained.log) | Off | 1,689 | 25.44 MiB | 55.6% | 27.44 ms | 70 |
| [Redraw at least every fourth frame](120-on-periodic.log) | On | 2,397 | 48.58 MiB | 17.9% | 17.15 ms | 0 |
| [Redraw at least every fourth frame](120-off-periodic.log) | Off | 2,398 | 46.70 MiB | 18.5% | 17.51 ms | 0 |

The [first variant](retained.py) skipped every unchanged image. Ebitengine v2.10.7 [stops swapping after four clean draws and applies a 60 Hz wait on skipped swaps](https://github.com/hajimehoshi/ebiten/blob/v2.10.7/internal/ui/context.go#L263-L416). Polling fell to about 84.5 Hz and the update gaps make this a poor fit for Gotris.

The [second variant](periodic.py) resubmitted the retained image at least every fourth window frame. It kept the 120 Hz polling rate and cut Metal work while leaving the macOS window calls in place. The VSync-on run had one catch-up tick. Neither periodic run exceeded 25 ms between updates. One controller-policy trial lost focus and was discarded before a successful rerun.

**Recommendation.** Keep the shipped Gotris settings for now. Test retained drawing upstream in Turbo Graphics, including resize, display changes, transparency, occlusion, focus return and end-to-end controller latency. The four-frame threshold is an Ebitengine implementation detail. A longer-term option is to let Ebitengine pace skipped swaps at the requested polling rate. Native-side work in Ebitengine could also reduce repeated Objective-C calls and temporary argument allocations for Metal and Cocoa. Each prototype result is a single run on one Mac, with no validation of display fidelity or hardware input delay.

## Profiling method and files

Each process used `GODEBUG=memprofilerate=1` except for the two controls. The [probe](probe.go.txt) took two `runtime.MemProfile` snapshots in preallocated buffers and subtracted counters for identical stacks, including freed objects. Each snapshot followed two forced collections. The separate `runtime.MemStats` measurements exclude those collections, CSV export and symbolization. The first checkpoint can shift the timing of a few polls. The full baseline profiles agree byte-for-byte with the `TotalAlloc` deltas. Use the logs' `objects` for `Mallocs`. Stack object counts differ because Go can pack tiny allocations together. The allocation rate measures Go bytes per second, independent of garbage collection frequency.

The [profiles directory](profiles/) contains eight pairs of files. Each `.csv.gz` holds bytes, objects and symbolized stacks, innermost frame first. The [converter](convert.go.txt) exported the same samples as `.pb.gz` files for Go's pprof tool. These support function and line analysis without the original binary. The two control runs recorded counters only.

Run these commands from this directory to compare the VSync-on profiles and regenerate the breakdown. Replace `on` with `off` in both filenames for the controller policy.

```sh
go tool pprof -top -cum -alloc_space -base=profiles/60-on-full.pb.gz profiles/120-on-full.pb.gz
python3 analyze.py
```

## Reproduction

From the Gotris root on macOS with Go, Python 3 and Git installed, run the [replay script](reproduce.sh). Keep each window focused until it closes automatically. Allow about four minutes for ten runs.

```sh
sh docs/benchmarks/window-allocations/reproduce.sh
```

The script exports the measured Gotris revision to a temporary directory and [instruments](instrument.py) its vendored copy of Turbo Graphics. It writes logs, uncompressed stack CSVs and a breakdown to the results directory printed at startup. The checkout and installed dependencies stay unchanged.
