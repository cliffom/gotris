package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
)

const (
	perfEnv      = "GOTRIS_PERF"
	perfNative   = "native"
	perfUncapped = "uncapped"
	perfPaced    = "paced"
	perfSoak     = "soak"
)

// Run only in a dedicated test binary. Turbo Graphics must run on the main
// thread and permits one window per process.
func TestMain(m *testing.M) {
	switch mode := os.Getenv(perfEnv); mode {
	case perfNative, perfUncapped, perfPaced:
		runReplay(mode)
	case perfSoak:
		runSoak()
	case "":
		m.Run()
	default:
		fmt.Fprintf(os.Stderr, "unknown %s mode %q\n", perfEnv, mode)
		os.Exit(2)
	}
}

// A repeatable two-second sequence: rotate, move, drop into a well, clear
// four rows, hold and rotate the replacement. No random draws in the loop.
const cycle = 120

func replay(s *graphics.Canvas, g *game, frame int, force bool) bool {
	i := frame % cycle
	if i == 0 {
		*g = benchmarkGame(8)
	}
	input := controls{
		down: i < 55 && i%5 == 0,
		drop: i == 60,
		hold: i == 90,
	}
	switch i {
	case 5:
		input.rotate = clockwise
	case 20:
		input.dx = -1
	case 35:
		input.dx = 1
	case 100:
		input.rotate = counterclockwise
	}
	if force || i == 0 {
		g.update(input, frameStep)
		drawForeground(s, g, nil)
		return true
	}
	redrawn, _ := g.frame(s, input, frameStep)
	return redrawn
}

func TestReplay(t *testing.T) {
	s := benchmarkCanvas()
	var g game
	for i := range cycle {
		replay(s, &g, i, false)
	}
	if g.over || g.lines != 4 || !g.holdUsed {
		t.Fatal("benchmark replay did not complete a four-row clear and hold")
	}
}

func TestFrameClock(t *testing.T) {
	var clock frameClock
	start := time.Unix(0, 0)
	clock.advance(start)
	if clock.next.Sub(start) != time.Second/60 {
		t.Fatal("first deadline should be one frame away")
	}
	clock.advance(clock.next.Add(time.Millisecond))
	if clock.next.Sub(start) != 2*frameStep {
		t.Fatal("small wakeup delays should not accumulate")
	}
	resume := start.Add(time.Minute)
	clock.advance(resume)
	if clock.next != resume.Add(frameStep) {
		t.Fatal("missed frames should not trigger catch-up work")
	}
}

func TestIdleFrameDoesNotRedraw(t *testing.T) {
	screen := benchmarkCanvas()
	g := benchmarkGame(8)
	allocs := testing.AllocsPerRun(100, func() {
		if redrawn, _ := g.frame(screen, controls{}, time.Millisecond); redrawn {
			t.Fatal("unchanged frame redrew the canvas")
		}
	})
	if allocs != 0 {
		t.Fatalf("idle frame allocated %.1f objects", allocs)
	}
}

func memory(frame int) {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("frame=%d heap_B=%d objects=%d goroutines=%d total_B=%d gc=%d\n",
		frame, m.HeapAlloc, m.HeapObjects, runtime.NumGoroutine(), m.TotalAlloc, m.NumGC)
}

func summarize(label string, samples []time.Duration) {
	slices.Sort(samples)
	n := len(samples)
	var sum time.Duration
	var over, late int
	for _, d := range samples {
		sum += d
		if d > frameStep {
			over++
		}
		if d > frameStep*3/2 {
			late++
		}
	}
	ms := func(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
	fmt.Printf("%s n=%d mean=%.4f p50=%.4f p95=%.4f p99=%.4f max=%.4f ms >16.67ms=%d >25ms=%d\n",
		label, n, ms(sum)/float64(n), ms(samples[n/2]), ms(samples[n*95/100]), ms(samples[n*99/100]), ms(samples[n-1]), over, late)
}

// One hour of simulated time at 60 Hz, deliberately redrawing every frame.
func runSoak() {
	const batch = 60 * 60 * 5
	screen := benchmarkCanvas()
	var g game
	samples := make([]time.Duration, batch)
	for i := range 10 * cycle {
		replay(screen, &g, i, true)
	}
	memory(0)
	for block := range 12 {
		for i := range samples {
			start := time.Now()
			replay(screen, &g, i, true)
			samples[i] = time.Since(start)
		}
		summarize("forced", samples)
		memory((block + 1) * batch)
	}
	runtime.KeepAlive(screen)
	runtime.KeepAlive(samples)
}

func runReplay(mode string) {
	const warm = 2 * cycle
	const batch = 5 * cycle
	frames := 30 * cycle
	if mode == perfNative {
		// Keep the focused window session short at 60 Hz.
		frames = 10 * cycle
	}
	screen := benchmarkCanvas()
	var g game
	gaps, work := make([]time.Duration, frames), make([]time.Duration, frames)
	var prev time.Time
	var clock frameClock
	i, draws := -warm, 0
	next := func(_ graphics.Input) bool {
		if i == 0 {
			memory(0)
		}
		start := time.Now()
		if mode != perfUncapped {
			start = clock.wait()
		}
		if i > 0 {
			gaps[i-1] = start.Sub(prev)
		}
		if i == frames {
			memory(frames)
			return false
		}
		prev = start
		redrawn := replay(screen, &g, i+warm, false)
		if i >= 0 {
			work[i] = time.Since(start)
			if redrawn {
				draws++
			}
		}
		i++
		return true
	}
	if mode == perfPaced {
		for next(graphics.Input{}) {
		}
	} else {
		// An unfocused window gets no callbacks. Do not leave it open forever.
		timeout := time.AfterFunc(time.Minute, func() {
			fmt.Fprintln(os.Stderr, "native run timed out")
			os.Exit(1)
		})
		defer timeout.Stop()
		if err := screen.Animate(next); err != nil {
			panic(err)
		}
	}
	if i != frames {
		panic("incomplete run")
	}
	fmt.Printf("frames=%d redraws=%d\n", frames, draws)
	for j := 0; j < frames; j += batch {
		summarize("cadence", gaps[j:j+batch])
		summarize("work", work[j:j+batch])
	}
	summarize("all cadence", gaps)
	summarize("all work", work)
}
