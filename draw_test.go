package main

import "testing"

// A retained frame must match a full repaint, including pixels uncovered
// when an outline moves, a row shrinks or a message goes away.
func TestIncrementalDraw(t *testing.T) {
	screen, full := benchmarkCanvas(), benchmarkCanvas()
	var g game
	check := func(frame int) {
		t.Helper()
		draw(full, &g)
		for y := range height {
			for x := range width {
				if got, want := screen.GetPixel(x, y), full.GetPixel(x, y); got != want {
					t.Fatalf("frame %d at (%d,%d): got %06x, want %06x", frame, x, y, got, want)
				}
			}
		}
	}
	for i := range cycle {
		if replay(screen, &g, i, false) {
			check(i)
		}
	}
	for i, input := range []controls{
		{pause: true}, {pause: true}, {drop: true}, {restart: true}, {start: true}, {hold: true},
	} {
		g.frame(screen, input, frameStep)
		check(cycle + i)
	}
}
