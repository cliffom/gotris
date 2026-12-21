package main

import (
	"fmt"
	"math"
	"testing"
)

// A full foreground repaint exercises the playfield and all seven preview
// slots. Creating a fresh view for any of them would allocate on each draw.
func TestForegroundReusesViews(t *testing.T) {
	r := benchmarkRenderer()
	g := benchmarkGame(8)
	if got := testing.AllocsPerRun(100, func() { r.drawForeground(&g, nil) }); got != 0 {
		t.Fatalf("foreground repaint allocated %.1f objects", got)
	}
}

// A retained frame must match a full repaint, including pixels uncovered
// when an outline moves, a row shrinks or a message goes away.
func TestIncrementalDraw(t *testing.T) {
	r, full := benchmarkRenderer(), benchmarkRenderer()
	var g game
	check := func(frame int) {
		t.Helper()
		full.draw(&g)
		for y := range height {
			for x := range width {
				if got, want := r.screen.GetPixel(x, y), full.screen.GetPixel(x, y); got != want {
					t.Fatalf("frame %d at (%d,%d): got %06x, want %06x", frame, x, y, got, want)
				}
			}
		}
	}
	for i := range cycle {
		if replay(r, &g, i, false) {
			check(i)
		}
	}
	frame := cycle
	for _, input := range []controls{
		{help: true}, {help: true}, {pause: true}, {help: true}, {help: true}, {pause: true},
		{drop: true}, {restart: true}, {help: true}, {help: true}, {start: true}, {hold: true},
		{cycleSky: true}, {pause: true}, {cycleSky: true}, {restart: true}, {cycleSky: true},
		{mute: true}, {cycleSky: true}, {help: true}, {mute: true}, {help: true},
	} {
		g.frame(r, input, frameStep)
		check(frame)
		frame++
	}

	// Cross each scenery boundary with a four-row clear. The held piece,
	// score panel and remaining stack must survive the full repaint.
	for i, scene := range []scenery{moonlight, aurora, sunrise, glitch, sunset} {
		g = benchmarkGame(8)
		g.lines = (i+1)*30 - 1
		r.draw(&g)
		g.frame(r, controls{rotate: clockwise, drop: true}, frameStep)
		if g.scenery() != scenery(i) || g.clearLeft == 0 {
			t.Fatalf("unexpected scene or missing clear at level %d", g.level())
		}
		g.frame(r, controls{}, clearDuration)
		if g.scenery() != scene || g.level() != 4+i*3 {
			t.Fatalf("got scene %d at level %d after clear", g.scenery(), g.level())
		}
		check(frame)
		g.frame(r, controls{restart: true}, frameStep)
		check(frame + 1)
		frame += 2
	}
}

func TestScoreText(t *testing.T) {
	var buf scoreText
	for _, n := range []int{0, 1, 99, 100, 999999, 1000000, math.MaxInt, -1} {
		for _, width := range []int{2, 6} {
			if got, want := string(buf.number(n, width)), fmt.Sprintf("%0*d", width, n); got != want {
				t.Errorf("number(%d, %d) = %q, want %q", n, width, got, want)
			}
		}
	}
	for _, tc := range []struct {
		streak int
		want   string
	}{{0, "COMBO 0"}, {1, "COMBO 0"}, {13, "COMBO 12"}} {
		if got := string(buf.combo(tc.streak)); got != tc.want {
			t.Errorf("combo(%d) = %q, want %q", tc.streak, got, tc.want)
		}
	}
	for _, tc := range []struct {
		a    award
		want string
	}{
		{award{lines: 4, points: 800}, "QUAD +800"},
		{award{spin: miniSpin, points: 100}, "MINI T +100"},
		{award{lines: 2, spin: fullSpin, points: 18000}, "T-SPIN 2 +18000"},
		{award{lines: 4, perfect: true, points: math.MaxInt}, fmt.Sprintf("PERFECT 4 +%d", math.MaxInt)},
	} {
		if got := string(buf.award(tc.a)); got != tc.want {
			t.Errorf("award(%+v) = %q, want %q", tc.a, got, tc.want)
		}
	}
}

func TestScoreFormattingAllocations(t *testing.T) {
	s := benchmarkCanvas()
	// Measure Turbo's own cost so this also works with allocation-free fills.
	fill := testing.AllocsPerRun(100, func() { s.FillRectangle(52, 206, 236, 236, night) })
	g := game{score: math.MaxInt, lines: 123, clearStreak: 1234,
		lastAward: award{lines: 4, points: math.MaxInt, perfect: true}}
	panel := testing.AllocsPerRun(100, func() { drawScore(s, &g, nil) })
	if panel > 3*fill {
		t.Fatalf("score panel allocated %.0f objects, its three background fills account for %.0f", panel, 3*fill)
	}
}

func TestScorePanelClearsLongLabels(t *testing.T) {
	screen, want := benchmarkCanvas(), benchmarkCanvas()
	prev := game{score: 1234567, lines: 150, clearStreak: 101,
		lastAward: award{lines: 4, points: 141000, perfect: true}}
	drawScore(screen, &prev, nil)
	g := game{}
	drawScore(screen, &g, &prev)
	drawScore(want, &g, nil)
	for y := range height {
		for x := range width {
			if screen.GetPixel(x, y) != want.GetPixel(x, y) {
				t.Fatalf("stale score panel pixel at (%d,%d)", x, y)
			}
		}
	}
}
