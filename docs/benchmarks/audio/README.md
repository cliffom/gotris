# Gameplay sound effects and audio latency

**All four windowed runs averaged 60.00 FPS.** The 20 ms audio buffer reduced median macOS buffer turnaround by 91%, from 279.9 ms to 24.4 ms. With all effects enabled, the game allocated about 2.52 MiB more Go memory per 20-second replay. No update interval exceeded 25 ms.

Measured December 17, 2026 on an Apple M4 Max with Go 1.27.5, macOS arm64, Turbo Graphics v0.1.2, Oto v3.5.0 and a 900 × 612 canvas. The baseline (`5d0bddc`) plays only the unlock chime. The new build (`ff6c23d`) adds ten gameplay effects, prepares the clips at startup and requests 20 ms of output buffering.

## Windowed replay with playback

Each run measured 1,200 updates after 240 warm-up steps. The second pair reversed the build order. The same scripted inputs produced 225 redraws per run, including five background changes. The current build issued **32 playback calls** in each run. The harness checked the counts for all 11 clips, including three singles, two doubles, two triples and two quads.

| Run | Mean FPS | p99 interval | Longest interval | p99 game work | Max game work | Go bytes allocated |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| [Chime only](native-before.txt) | 60.00 | 17.650 ms | 19.619 ms | 0.119 ms | 1.353 ms | 31,481,128 |
| [All effects](native-current.txt) | 60.00 | 17.656 ms | 18.990 ms | 0.113 ms | 0.966 ms | 34,098,592 |
| [All effects, repeat](native-current-repeat.txt) | 60.00 | 17.646 ms | 17.691 ms | 0.115 ms | 0.980 ms | 34,234,608 |
| [Chime only, repeat](native-before-repeat.txt) | 60.00 | 17.621 ms | 17.670 ms | 0.118 ms | 0.960 ms | 31,564,240 |

Intervals measure time between callbacks. Game work includes updates, drawing and sending events, and excludes waiting, presentation and the background audio worker. The two longest updates in the full-audio runs both drew the glitch scene. Allocation totals include window and audio activity. They count all Go allocations during the run, including memory later reclaimed. The full-audio build prepared clips before measurement. The baseline opened its audio device at unlock during measurement.

## Audio buffer timing

Both probes used `ff6c23d` with the same synthesized rotation chirp. Only the requested output buffer size changed. Each process issued 30 requests after warm-up. The [instrumented Oto driver](oto.patch) recorded the first buffer containing nonzero samples, silenced the output and recorded when macOS returned that buffer for reuse.

| Time from the playback request | [Oto default, 256 ms](latency-default.txt) | [20 ms request](latency-20ms.txt) |
| --- | ---: | ---: |
| Median to first mix | 23.93 ms | 3.75 ms |
| Median to buffer return | 279.89 ms | 24.38 ms |
| Longest to buffer return | 303.87 ms | 31.99 ms |

These software timestamps exclude input polling and cannot establish when sound reaches the listener. The line-clear cue also moved from the end of the 320 ms animation to the first flash. The rotation probe isolates buffering from that separate timing change.

## Synthesis and dispatch

The [sound benchmarks](sound.txt) used six 300 ms samples. Generating all 11 clips took a median **5.19 ms** and about **465 KiB** in 13 allocations. The audio worker does this once at startup. This excludes opening the device and creating players.

The idle event check took 2.91 ns, a rotation took 19.69 ns and a hard drop plus clear took 38.20 ns. All three reported zero heap allocations. The [queue benchmark](../../../cmd/gotris/effects_test.go) drains the queue synchronously, so these values include the drain and exclude concurrent playback.

## Audio memory and buffer choice

**Keep the 20 ms output buffer and Oto's default read-ahead buffer for each player.** The game already generates the clips once and reuses its players. All four windowed replays sustained 60 FPS and recorded six garbage collections each, including the forced collection at the end.

The extra 2.52 MiB allocated over 20 seconds averages **129 KiB/s**. Some of that memory was reclaimed during playback. After the final collection, the full-audio build averaged **0.79 MiB more live Go heap** than the chime-only build. This compares the two builds at the end of the replay. It includes the clips prepared at startup and does not represent growth every 20 seconds.

To isolate playback, a temporary copy of `ff6c23d` ran the same 32 sound requests twice per setting with the players muted and no rendering. Only the per-player read-ahead setting changed. Both processes used 20 ms of output buffering. The [allocation profiles](allocation-profile.txt) exclude the test harness and profiler. Most allocations came from Oto's mixer and the macOS audio callback path.

| Per-player read-ahead | Bytes allocated over two replays | Objects allocated over two replays |
| --- | ---: | ---: |
| Oto default | 4,545,792 | 52,333 |
| 4 KiB | 3,512,504 | 54,408 |

Smaller buffers saved **22.7% of allocated bytes** in the audio-only test, about 0.49 MiB per replay, while increasing the allocation count by **4.0%**. With the default buffers, live Go heap after collection rose by only 288 bytes between the first and second replays. These short runs cannot establish long-term memory use. Revisit the settings if longer sessions show sustained heap growth, frame drops or audio glitches.

## Offscreen gameplay

Medians of six 300 ms samples per workload, alternating which revision ran first in each pair. The [baseline](micro-before.txt) and [new build](micro-current.txt) both recorded **zero heap allocations** in the update, foreground drawing and replay benchmarks. These tests exercise the game logic that reports sound events. They skip the audio worker and device.

| Workload | Chime only | All effects |
| --- | ---: | ---: |
| Gravity step | 78.68 ns | 88.75 ns |
| Rotation and gravity | 116.30 ns | 125.45 ns |
| Hard drop into a four-row clear | 306.65 ns | 376.10 ns |
| Empty field | 48.79 µs | 48.42 µs |
| 16-row stack | 96.84 µs | 96.61 µs |
| Four-row clear animation | 87.56 µs | 86.98 µs |
| Score panel | 10.23 µs | 9.87 µs |
| 120-step replay | 269.88 µs | 281.78 µs |

The largest relative change was the hard drop (+22.6%, about 69 ns). The new build counts full rows at the first flash to select the clear sound. The 120-step replay took 11.9 µs longer (+4.4%). The sample ranges overlapped at 266.8–282.6 µs before and 265.4–303.6 µs after. The logs also include all five scene changes, shortcut checks and unlock chime synthesis.

## Simulated hour

The [baseline](soak-before.txt) and [new](soak-current.txt) stress runs each forced 216,000 foreground repaints in 12 equal batches. These runs test the game and renderer with playback disabled. They cannot establish long-term audio memory use.

| Metric | Chime only | All effects |
| --- | ---: | ---: |
| Mean work per frame | 67.68 µs | 67.73 µs |
| Worst batch p99 | 90.6 µs | 105.4 µs |
| Longest frame | 1.085 ms | 5.529 ms |
| Frames over 16.67 ms | 0 | 0 |
| Cumulative Go bytes allocated, including harness | 36,688 | 34,528 |
| Live heap change after collection | +2,664 B | +2,984 B |

Both processes had one goroutine at every checkpoint and 12 forced collections with no additional collections.

## Reproduce the measurements

Run from the repository root on macOS. The commands below use temporary copies of the measured revisions. The native runs open windows and play sound. Keep them focused without pressing keys.

### Offscreen measurements

```sh
set -e
dir=$(mktemp -d)
mkdir "$dir/before" "$dir/current"
git archive 5d0bddc -- '*.go' go.mod go.sum testdata | tar -x -C "$dir/before"
git archive ff6c23d -- '*.go' go.mod go.sum testdata | tar -x -C "$dir/current"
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
go test -count=6 -run '^$' -bench '^BenchmarkSound' -benchmem -benchtime=300ms ./cmd/gotris > "$dir/sound.txt"
```

### Native replay

The [setup script](prepare_native.py) adapts the [shared replay](native.go.txt) to each revision's frame and audio functions. It counts calls to the new build's players after each play request. The scripted loss at step 1085 leaves time for the fanfare to finish.

```sh
python3 docs/benchmarks/audio/prepare_native.py "$dir"
for v in before current; do
  (cd "$dir/native-$v" && gofmt -w native_test.go performance_test.go sound.go && go test -c -o "../native-$v.test" .)
done
for run in before current current-repeat before-repeat; do
  v=${run%-repeat}
  GOTRIS_PERF=audio "$dir/native-$v.test" > "$dir/native-$run.txt" 2>&1
done
```

### Silent macOS timing probe

The [probe setup](prepare_latency.sh) patches a temporary copy of Oto, leaving the Go module cache unchanged. The [test](latency.go.txt) varies the spacing of requests to sample different phases of the audio queue. Logs give both elapsed times in microseconds.

```sh
sh docs/benchmarks/audio/prepare_latency.sh "$dir"
for size in default 20ms; do
  "$dir/latency-$size.test" -test.run '^TestOutputTiming$' -test.timeout 30s -test.v > "$dir/latency-$size.txt" 2>&1
done
```
