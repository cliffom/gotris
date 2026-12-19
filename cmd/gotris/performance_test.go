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
	perfEnv       = "GOTRIS_PERF"
	perfNative    = "native"
	perfFixed     = "fixed"
	perfNativePad = "native-pad"
	perfFixedPad  = "fixed-pad"
	perfUncapped  = "uncapped"
	perfPaced     = "paced"
	perfSoak      = "soak"
)

// Run only in a dedicated test binary. Turbo Graphics must run on the main
// thread and permits one window per process.
func TestMain(m *testing.M) {
	switch mode := os.Getenv(perfEnv); mode {
	case perfNative, perfFixed, perfNativePad, perfFixedPad, perfUncapped, perfPaced:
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
// Preserve the original 16,666,666 ns replay step so the reference frames
// and benchmark workload stay identical across versions.
const cycle = 120
const frameStep = time.Second / updateHz

func replayInput(i int) controls {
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
	return input
}

func replay(s *graphics.Canvas, g *game, frame int, force bool) bool {
	i := frame % cycle
	if i == 0 {
		*g = benchmarkGame(8)
	}
	input := replayInput(i)
	if force || i == 0 {
		g.update(input, frameStep)
		drawForeground(s, g, nil)
		return true
	}
	redrawn, _ := g.frame(s, input, frameStep)
	return redrawn
}

// AnimateFixed can issue several updates before drawing. Compare the final
// state with the last picture, even if only the first tick changed a tile.
type fixedReplay struct {
	before game
	ticks  int
	full   bool
}

func (r *fixedReplay) update(g *game, frame int) {
	r.ticks++
	i := frame % cycle
	if i == 0 {
		*g = benchmarkGame(8)
		r.full = true
	}
	g.update(replayInput(i), frameStep)
}

func (r *fixedReplay) draw(s *graphics.Canvas, g *game) bool {
	r.ticks = 0
	if r.full {
		r.full = false
		r.before = *g
		drawForeground(s, g, nil)
		return true
	}
	return g.redrawSince(s, &r.before)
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

func TestFixedReplay(t *testing.T) {
	screen, reference := benchmarkCanvas(), benchmarkCanvas()
	var g, want game
	var pending fixedReplay
	// Include an idle tick, multiple updates per draw, and a batch that
	// crosses the reset at the start of the second cycle.
	for frame := range cycle + 2 {
		replay(reference, &want, frame, false)
		pending.update(&g, frame)
		if frame >= 2 && (frame-1)%15 != 0 {
			continue
		}
		redrawn := pending.draw(screen, &g)
		if g != want || frame == 1 && redrawn {
			t.Fatalf("frame %d: replay mismatch or redundant redraw", frame)
		}
		for y := range height {
			for x := range width {
				if screen.GetPixel(x, y) != reference.GetPixel(x, y) {
					t.Fatalf("frame %d: batched draw differs at (%d,%d)", frame, x, y)
				}
			}
		}
	}
}

// Keep the original clock as the paced and native benchmark baseline.
type frameClock struct{ next time.Time }

func (c *frameClock) wait() time.Time {
	time.Sleep(time.Until(c.next))
	now := time.Now()
	c.advance(now)
	return now
}

func (c *frameClock) advance(now time.Time) {
	c.next = c.next.Add(frameStep)
	if !c.next.After(now) {
		c.next = now.Add(frameStep)
	}
}

func (g *game) frame(screen *graphics.Canvas, input controls, dt time.Duration) (bool, gameEvents) {
	before := *g
	events := g.update(input, dt)
	return g.redrawSince(screen, &before), events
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
	fixed := mode == perfFixed || mode == perfFixedPad
	controller := mode == perfNativePad || mode == perfFixedPad
	if mode == perfNative || fixed || controller {
		// Keep the focused window session short at 60 Hz.
		frames = 10 * cycle
	}
	screen := benchmarkCanvas()
	var g game
	gaps, work := make([]time.Duration, frames), make([]time.Duration, frames)
	var prev time.Time
	var clock frameClock
	var display controllerDisplay
	if controller {
		if runtime.GOOS != "darwin" {
			panic("controller VSync comparison requires macOS")
		}
		defer display.update(false)
	}
	var pending fixedReplay
	var catchups int
	i, draws := -warm, 0
	next := func(in graphics.Input) bool {
		if in.Interrupted() {
			fmt.Fprintln(os.Stderr, "replay interrupted, rerun with the window focused")
			os.Exit(1)
		}
		if controller {
			display.update(true)
		}
		if i == frames && pending.ticks > 0 {
			// Returning false here would skip the last batch's draw.
			return true
		}
		if i == 0 {
			memory(0)
		}
		start := time.Now()
		if !fixed && mode != perfUncapped {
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
		var redrawn bool
		if fixed {
			if i >= 0 && pending.ticks != 0 {
				catchups++
			}
			pending.update(&g, i+warm)
		} else {
			redrawn = replay(screen, &g, i+warm, false)
		}
		if i >= 0 {
			work[i] = time.Since(start)
			if redrawn {
				draws++
			}
		}
		i++
		return true
	}
	drawBatch := func() {
		start := time.Now()
		redrawn := pending.draw(screen, &g)
		if i > 0 {
			work[i-1] += time.Since(start)
			if redrawn {
				draws++
			}
		}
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
		options := graphics.WindowOptions{Title: "Gotris benchmark — " + mode}
		var err error
		if fixed {
			options.MaxFPS = maxFPS
			err = screen.AnimateFixed(updateHz, next, drawBatch, options)
		} else {
			err = screen.AnimateWithOptions(next, options)
		}
		if err != nil {
			panic(err)
		}
	}
	if i != frames {
		panic("incomplete run")
	}
	fmt.Printf("frames=%d redraws=%d\n", frames, draws)
	if fixed {
		fmt.Printf("catchup_ticks=%d\n", catchups)
	}
	for j := 0; j < frames; j += batch {
		summarize("cadence", gaps[j:j+batch])
		summarize("work", work[j:j+batch])
	}
	summarize("all cadence", gaps)
	summarize("all work", work)
}
