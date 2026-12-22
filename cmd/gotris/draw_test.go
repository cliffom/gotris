package main

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"
	"time"
)

// A full game draw would hide any writes inside the frame under drawField.
func TestPlayfieldFrame(t *testing.T) {
	got, want := newRenderer(benchmarkCanvas()), newRenderer(benchmarkCanvas())
	got.screen.Clear(gold)
	want.screen.Clear(gold)
	drawFrame(got.frame)
	// The old filled panel defines the rim and its stepped corners. Restore
	// the original pixels where the field must remain untouched.
	panel(want.frame)
	want.field.Clear(gold)
	for y := range height {
		for x := range width {
			if got.screen.GetPixel(x, y) != want.screen.GetPixel(x, y) {
				t.Fatalf("playfield frame differs at (%d,%d)", x, y)
			}
		}
	}
}

func TestSoloPortrait(t *testing.T) {
	r := newRenderer(newSpriteCanvas(versusWidth, versusHeight))
	g := benchmarkGame(16)
	g.lines = 26 // The clear changes the sky mid-jump.
	r.draw(&g)
	before := g
	if r.portrait.drawn.face != nervous {
		t.Fatal("expected a nervous gopher at the fifth visible row")
	}
	check := func(want gopherFace) {
		t.Helper()
		if !r.redrawSince(&g, &before) || r.portrait.drawn.face != want {
			t.Fatalf("got pose %+v, want face %d", r.portrait.drawn, want)
		}
		// A fresh render has no cached sky or previous pose to leak through.
		fresh := newRenderer(newSpriteCanvas(versusWidth, versusHeight))
		fresh.draw(&g)
		a, b := make([]byte, portraitWidth*portraitHeight*4), make([]byte, portraitWidth*portraitHeight*4)
		r.portrait.area.ReadPixels(a)
		fresh.portrait.area.ReadPixels(b)
		if !bytes.Equal(a, b) {
			t.Fatalf("stale portrait pixels on scene %d", g.scenery())
		}
	}
	g.update(controls{rotate: clockwise, drop: true}, frameStep)
	check(cheering)
	g.update(controls{}, clearDuration)
	check(cheering)
	if r.portrait.scene != moonlight {
		t.Fatal("the celebration should continue against the new sky")
	}
	g.update(controls{}, cheerDuration-clearDuration)
	check(openEyes)
	g.over = true
	check(knockedOut)
	g.update(controls{restart: true}, frameStep)
	check(openEyes)
}

func TestSoloBlinkRedraw(t *testing.T) {
	r := benchmarkRenderer()
	g := benchmarkGame(0)
	g.elapsed = 2 * time.Second
	r.draw(&g)
	before := g
	r.score.Pixel(12, 12, gold)
	g.update(controls{}, 70*time.Millisecond)
	if !r.redrawSince(&g, &before) || r.portrait.drawn.face != closedEyes {
		t.Fatal("a blink should redraw the gopher between gravity steps")
	}
	if r.score.GetPixel(12, 12) != gold || r.redrawSince(&g, &before) {
		t.Fatal("blink repainted the score or redrew an unchanged pose")
	}
}

// Check the title before the glitch scanlines shift any of its pixels.
func TestTitleBounds(t *testing.T) {
	r := newRenderer(benchmarkCanvas())
	for _, tc := range []struct {
		scene scenery
		want  image.Rectangle
	}{
		{sunset, image.Rect(39, 16, 249, 66)},
		{glitch, image.Rect(34, 16, 254, 66)},
	} {
		r.screen.Clear(lilac)
		drawTitle(r.title, tc.scene)
		var got image.Rectangle
		for y := range height {
			for x := range width {
				if r.screen.GetPixel(x, y) != lilac {
					got = got.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if got != tc.want {
			t.Errorf("scene %d title bounds %v, want %v", tc.scene, got, tc.want)
		}
	}
}

// Repaint both overlays as well as the score, playfield and previews.
// Creating a fresh view for any of them would allocate on each draw.
func TestForegroundReusesViews(t *testing.T) {
	r := benchmarkRenderer()
	g := benchmarkGame(8)
	for _, state := range []string{"playing", "paused", "help"} {
		g.paused = state != "playing"
		if state == "help" {
			g.dialog = dialog{page: helpPage, row: helpRow}
		}
		if got := testing.AllocsPerRun(100, func() { r.drawForeground(&g, nil) }); got != 0 {
			t.Fatalf("%s foreground repaint allocated %.1f objects", state, got)
		}
	}
}

// Mark pixels that a panel fill or slot clear would overwrite. Comparing
// final frames alone cannot detect redundant draws of unchanged controls.
func TestSelectivePanelUpdates(t *testing.T) {
	r := benchmarkRenderer()
	prev := benchmarkGame(0)
	r.draw(&prev)
	r.pauseButton.area.Pixel(8, 8, gold)
	r.menuButton.Pixel(8, 8, gold)
	r.holdSlot.Pixel(0, 0, gold)
	for _, slot := range r.nextSlots {
		slot.Pixel(0, 0, gold)
	}

	g := prev
	g.holdUsed = true
	g.next[0] = g.next[1]
	r.drawPanels(&g, &prev)
	if r.holdSlot.GetPixel(0, 0) != gold {
		t.Error("dimming Hold repainted the held piece")
	}
	if r.nextSlots[0].GetPixel(0, 0) != night {
		t.Error("changed Next slot was not cleared")
	}
	for i, slot := range r.nextSlots[1:] {
		if slot.GetPixel(0, 0) != gold {
			t.Errorf("unchanged Next slot %d was repainted", i+1)
		}
	}
	if r.menuButton.GetPixel(8, 8) != gold {
		t.Error("preview update repainted Menu")
	}

	prev = g
	g.muted = true
	r.drawPanels(&g, &prev)
	if r.menuButton.GetPixel(8, 8) != gold || r.pauseButton.area.GetPixel(8, 8) != gold {
		t.Error("changing sound repainted static controls")
	}
}

func TestMuteOnlyRedraw(t *testing.T) {
	got, want := benchmarkRenderer(), benchmarkRenderer()
	a, b := make([]byte, width*height*4), make([]byte, width*height*4)
	// Mark the exposed field and the center of any overlay. Repainting
	// either would erase a mark even if the final artwork looked identical.
	mark := func(r *renderer) {
		r.field.Pixel(0, 0, 0x010203)
		r.field.Pixel(cols*cell/2, visibleRows*cell/2, 0x010203)
	}
	for _, tc := range muteFrameCases() {
		t.Run(tc.name, func(t *testing.T) {
			g := tc.g
			got.draw(&g)
			mark(got)
			before := g
			for _, muted := range []bool{true, false} {
				g.update(controls{mute: true}, frameStep)
				if g.muted != muted || !got.redrawSince(&g, &before) || before != g {
					t.Fatalf("muted=%t: retained state out of sync", muted)
				}
				want.draw(&g)
				mark(want)
				got.screen.ReadPixels(a)
				want.screen.ReadPixels(b)
				if !bytes.Equal(a, b) {
					t.Fatalf("muted=%t: incorrect labels or redundant repaint", muted)
				}
				if got.redrawSince(&g, &before) {
					t.Fatal("idle frame redrew after Mute")
				}
			}
			if allocs := testing.AllocsPerRun(100, func() {
				g.muted = !g.muted
				got.redrawSince(&g, &before)
			}); allocs != 0 {
				t.Fatalf("Mute redraw allocated %.1f objects", allocs)
			}
		})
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
		{mute: true, dx: -1}, {mute: true, pause: true},
		{menu: menuDown}, {menu: menuDown}, {menu: menuAccept},
		{mute: true, cycleSky: true}, {menu: menuBack}, {mute: true, pause: true},
		{drop: true}, {restart: true}, {start: true}, {hold: true},
		{cycleSky: true}, {pause: true}, {cycleSky: true}, {restart: true}, {cycleSky: true},
		{mute: true}, {cycleSky: true}, {start: true}, {pause: true},
		{menu: menuDown}, {menu: menuDown}, {menu: menuAccept}, {mute: true}, {menu: menuAccept},
	} {
		g.frame(r, input, frameStep)
		check(frame)
		frame++
	}

	// A hard drop and Mute can arrive on separate ticks before one draw.
	g = benchmarkGame(8)
	r.draw(&g)
	before := g
	g.update(controls{drop: true}, frameStep)
	g.update(controls{mute: true}, frameStep)
	r.redrawSince(&g, &before)
	check(frame)
	frame++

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
	s := benchmarkRenderer().score
	// Measure Turbo's own cost so this also works with allocation-free fills.
	fill := testing.AllocsPerRun(100, func() { s.FillRectangle(14, 40, 198, 70, night) })
	g := game{score: math.MaxInt, lines: 123, clearStreak: 1234,
		lastAward: award{lines: 4, points: math.MaxInt, perfect: true}}
	panel := testing.AllocsPerRun(100, func() { drawScore(s, &g, nil) })
	if panel > 3*fill {
		t.Fatalf("score panel allocated %.0f objects, its three background fills account for %.0f", panel, 3*fill)
	}
}

func TestScorePanelClearsLongLabels(t *testing.T) {
	r, want := benchmarkRenderer(), benchmarkRenderer()
	prev := game{score: 1234567, lines: 150, clearStreak: 101,
		lastAward: award{lines: 4, points: 141000, perfect: true}}
	drawScore(r.score, &prev, nil)
	g := game{}
	drawScore(r.score, &g, &prev)
	drawScore(want.score, &g, nil)
	for y := range height {
		for x := range width {
			if r.screen.GetPixel(x, y) != want.screen.GetPixel(x, y) {
				t.Fatalf("stale score panel pixel at (%d,%d)", x, y)
			}
		}
	}
}
