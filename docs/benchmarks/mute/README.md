# Mute shortcut and button

**All eight accepted windowed replays averaged 60.00 FPS.** No interval exceeded 25 ms. The isolated M shortcut and button update took 5.09 µs per press with zero heap allocations. The largest consistent rendering change was an extra 3.3–3.8 µs per full foreground repaint.

Measured December 17, 2026 on an Apple M4 Max with Go 1.27.5, macOS arm64, Turbo Graphics v0.1.2 and Oto v3.5.0. The baseline (`d035e5b`) has all 11 effects. The new build (`7a87324`) adds the M shortcut, a persistent Mute or Unmute button and a matching Help entry.

## Windowed gameplay

| 20-second replay | p99 interval (ms) | Longest interval (ms) | p99 game work (ms) | Max game work (ms) | Go bytes allocated |
| --- | ---: | ---: | ---: | ---: | ---: |
| [Before](native-before.txt) | 17.6441 | 17.6854 | 0.4865 | 4.9438 | 34,017,936 |
| [Before, repeat](native-before-repeat.txt) | 17.6789 | 18.0250 | 0.5387 | 3.9585 | 34,225,304 |
| [Sound on](native-on.txt) | 17.6417 | 21.0367 | 0.3203 | 4.0795 | 34,372,328 |
| [Sound on, repeat](native-on-repeat.txt) | 17.6273 | 17.6785 | 0.3897 | 3.9123 | 34,654,864 |
| [Muted](native-muted.txt) | 17.6577 | 18.3730 | 0.6436 | 5.4670 | 32,176,920 |
| [Muted, repeat](native-muted-repeat.txt) | 17.6581 | 24.3542 | 0.4739 | 3.9290 | 32,182,000 |
| [Six toggles](native-toggle.txt) | 17.6708 | 19.1985 | 0.5365 | 4.8507 | 33,412,144 |
| [Six toggles, repeat](native-toggle-repeat.txt) | 17.6440 | 19.8788 | 0.4805 | 4.4858 | 33,374,072 |

With sound on, the new build averaged **0.37 MiB more cumulative allocations (+1.15%)** per replay than the baseline. Two runs per build are insufficient to attribute this difference to the button. Compared with sound on in the same build, muting throughout saved **2.23 MiB (6.76%)** per replay and toggling saved **1.07 MiB (3.25%)**. All eight runs recorded six garbage collections, including the forced collection at the end.

The [scripted replay](../audio/native.go.txt) ran for 1,200 updates after 240 warm-up steps. It exercised five background changes, the unlock code, start, pause, resume, rotations, hard drops, all four clear sizes and game over. Each run used the same 900 × 612 canvas and 20 ms output buffer.

- **Sound on** played all 32 effects on both builds.
- **Muted** pressed M during warm-up and issued zero playback calls across all 11 clips. The audio device stayed open.
- **Six toggles** pressed M at steps 60, 300, 540, 900, 1095 and 1155. Both runs recorded 14 plays and three stop requests, including a stop during the game-over fanfare. The unlock at step 269 stayed silent. Each press triggered a redraw. Three coincided with other redraws, so the total rose from 225 to 228.

Across the 12 toggle frames, median game work was 61.9 µs and the maximum was 0.537 ms. This includes the game update, rendering and sending audio requests. The offscreen toggle test below isolates the cost on a stationary board. Neither measurement captures when a listener hears silence.

Intervals measure time between updates. Game work excludes waiting, presentation and the background audio worker. Allocation totals include the window and audio worker, including bytes later reclaimed. The [setup script](prepare_native.py) counts calls on the audio worker and checks each clip's count before accepting the replay.

The second group reversed the order of the first. The [initial baseline](interrupted-before.txt) had a 14.2-second gap between updates while the longest measured game work was 5.76 ms. We excluded that interrupted sample and reran it at the end. Both accepted baseline runs therefore followed the new build's runs.

## Offscreen gameplay

Medians of six 300 ms samples per workload from the [previous build](micro-before.txt) and [mute build](micro-current.txt). Each group of four runs reversed the order for its second pair.

| Workload | Before | With mute button |
| --- | ---: | ---: |
| Gravity step | 86.51 ns | 86.66 ns |
| Rotation and gravity | 122.85 ns | 123.70 ns |
| Hard drop into a four-row clear | 370.4 ns | 362.6 ns |
| Empty field | 47.65 µs | 51.45 µs |
| 16-row stack | 95.38 µs | 99.15 µs |
| Four-row clear animation | 86.49 µs | 89.78 µs |
| Score panel | 9.64 µs | 9.57 µs |
| 120-step replay | 263.86 µs | 268.49 µs |
| Generate all clips at startup | 5.05 ms | 4.98 ms |
| Queue a rotation | 19.41 ns | 19.37 ns |
| Queue a hard drop and clear | 35.94 ns | 36.66 ns |

The new [HUD](../../../cmd/gotris/hud.go) draws the button on a full foreground repaint or when mute changes. Forcing a full foreground repaint added 3.3–3.8 µs across the three board layouts. The incremental replay took 4.63 µs longer over 120 steps (+1.8%). The sample ranges overlapped. Both revisions recorded **zero heap allocations** for gameplay, foreground drawing and sound dispatch. Startup synthesis used a median of 476,448 bytes in 13 allocations on each build.

The [toggle benchmark](toggle.go.txt) alternated muting and unmuting a stationary board. Each press updated the game and redrew the prompt. The test drained stop requests synchronously without opening an audio device. The [six samples](toggle.txt) ranged from 5.04 to 5.11 µs per press, with a median of **5.09 µs and zero heap allocations**.

## Simulated hour

The [previous build](soak-before.txt) and [mute build](soak-current.txt) each ran 216,000 fixed steps with a forced foreground repaint every step. This deliberately redraws the button much more often than ordinary play. Playback and native presentation are disabled.

| Metric | Before | With mute button |
| --- | ---: | ---: |
| Mean work per frame | 65.90 µs | 69.18 µs |
| Worst batch p99 | 89.8 µs | 92.0 µs |
| Longest frame | 0.1940 ms | 0.2055 ms |
| Frames over 16.67 ms | 0 | 0 |
| Cumulative Go bytes allocated, including harness | 36,688 | 37,120 |
| Live Go heap change after collection | +2,664 B | +2,984 B |

Both processes had one goroutine at every checkpoint and 12 forced collections with no additional collections.

## macOS audio timing

The [silent timing probe](../audio/latency.go.txt) sent 30 rotation cues per buffer size on `7a87324`. Only the requested output buffer changed.

| Time from request | [Oto default, 256 ms](latency-default.txt) | [Game setting, 20 ms](latency-20ms.txt) |
| --- | ---: | ---: |
| Median to first mix | 27.91 ms | 3.95 ms |
| Median to buffer return | 283.79 ms | 23.75 ms |
| Longest to buffer return | 320.09 ms | 30.78 ms |

The 20 ms setting reduced median buffer turnaround by 91.6% in this run. The [previous audio benchmark](../audio/README.md) measured 24.38 ms at the same setting. These software timestamps exclude input polling and do not measure speaker latency.

## Reproduce the measurements

Run from the repository root on macOS. These commands build temporary exports and keep the original source and module cache unchanged. The [window setup](prepare_native.py) uses the [same replay](../audio/native.go.txt) as the audio benchmarks. Leave the windows focused and avoid pressing keys. Sound plays during the baseline, enabled and toggle runs.

```sh
set -e
dir=$(mktemp -d)
mkdir "$dir/before" "$dir/current"
git archive d035e5b -- '*.go' go.mod go.sum testdata | tar -x -C "$dir/before"
git archive 7a87324 -- '*.go' go.mod go.sum testdata | tar -x -C "$dir/current"
for v in before current; do
  (cd "$dir/$v" && go test -c -o "../$v.test" . && "../$v.test")
done
for pair in 1 2 3; do
  for v in before current current before; do
    "$dir/$v.test" -test.run '^$' -test.bench . -test.benchmem -test.benchtime=300ms >> "$dir/micro-$v.txt"
  done
done
for v in current before; do
  GOTRIS_PERF=soak "$dir/$v.test" > "$dir/soak-$v.txt"
done

python3 docs/benchmarks/mute/prepare_native.py "$dir"
for v in before current; do
  (cd "$dir/native-$v" && gofmt -w native_test.go performance_test.go sound.go && go test -c -o "../native-$v.test" .)
done
sh docs/benchmarks/audio/prepare_latency.sh "$dir"
cp docs/benchmarks/mute/toggle.go.txt "$dir/current/toggle_test.go"
(cd "$dir/current" && go test -run '^$' -bench '^BenchmarkMuteToggle$' -count=6 -benchtime=300ms -benchmem .) > "$dir/toggle.txt"

for run in before on muted toggle toggle-repeat muted-repeat on-repeat before-repeat; do
  mode=${run%-repeat}
  v=current
  if [ "$mode" = before ]; then v=before; fi
  GOTRIS_PERF=audio MUTE_MODE="$mode" "$dir/native-$v.test" > "$dir/native-$run.txt" 2>&1
done
for size in default 20ms; do
  "$dir/latency-$size.test" -test.run '^TestOutputTiming$' -test.timeout 30s -test.v > "$dir/latency-$size.txt" 2>&1
done
```
