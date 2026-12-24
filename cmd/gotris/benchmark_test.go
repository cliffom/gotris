package main

import (
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

// A vertical I fits the open column. Fix the bag so the same pieces appear
// after the clear on every replay, without seeding the game's randomizer.
func benchmarkGame(stackHeight int) game {
	g := game{held: shapeO}
	g.bag = pieceBag{
		order:     [len(allShapes)]shape{shapeS, shapeO, shapeJ, shapeI, shapeZ, shapeL, shapeT},
		remaining: len(allShapes),
	}
	for i := range g.next {
		g.next[i] = g.bag.draw()
	}
	g.enter(shapeI)
	for y := rows - stackHeight; y < rows; y++ {
		for x := range cols {
			if x != 5 {
				g.board[y][x] = allShapes[(x/3+y/2)%len(allShapes)]
			}
		}
	}
	return g
}

func benchmarkCanvas() *graphics.Canvas {
	screen, err := graphics.New(width, height)
	if err != nil {
		panic(err)
	}
	return screen
}

func benchmarkRenderer() *renderer {
	r := newRenderer(benchmarkCanvas())
	r.backdrop(sunset)
	return r
}

// Measure the one-time cost of attaching the solo views to an existing screen.
func BenchmarkNewRenderer(b *testing.B) {
	screen := benchmarkCanvas()
	for b.Loop() {
		newRenderer(screen)
	}
}

// Isolate the decorative border from the landscape and playfield repaint.
func BenchmarkDrawFrame(b *testing.B) {
	r := newRenderer(benchmarkCanvas())
	for b.Loop() {
		drawFrame(r.frame)
	}
}

// Measure the lettering and shadows before any full-screen glitch effects.
func BenchmarkDrawTitle(b *testing.B) {
	r := newRenderer(benchmarkCanvas())
	for _, tc := range []struct {
		name  string
		scene scenery
	}{
		{"Normal", sunset},
		{"Glitch", glitch},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				drawTitle(r.title, tc.scene)
			}
		})
	}
}

// Repaint Hold and all six Next slots using the same cached views.
func BenchmarkDrawPreviews(b *testing.B) {
	r := benchmarkRenderer()
	g := benchmarkGame(0)
	for b.Loop() {
		r.drawPreviews(&g, nil)
	}
}

func BenchmarkOptions(b *testing.B) {
	r := benchmarkRenderer()
	d := dialog{page: optionsPage}
	muted := false
	for b.Loop() {
		d.draw(r.pausePanel, false, muted)
		muted = !muted
	}
}

func muteFrameCases() []struct {
	name string
	g    game
} {
	playing := benchmarkGame(8)
	paused, over := playing, playing
	paused.paused, over.over = true, true
	options := paused
	options.dialog.page = optionsPage
	help := paused
	help.dialog = dialog{page: helpPage, row: helpRow}
	return []struct {
		name string
		g    game
	}{
		{"Playing", playing},
		{"Pause", paused},
		{"Options", options},
		{"Help", help},
		{"Ready", game{ready: true, next: playing.next}},
		{"GameOver", over},
	}
}

// Include the game update and retained frame comparison. A zero time step
// keeps gravity from moving the active piece during the playing case.
func BenchmarkMuteFrame(b *testing.B) {
	for _, tc := range muteFrameCases() {
		b.Run(tc.name, func(b *testing.B) {
			g := tc.g
			r := benchmarkRenderer()
			r.draw(&g)
			before := g
			for b.Loop() {
				g.update(controls{mute: true}, 0)
				r.redrawSince(&g, &before)
			}
		})
	}
}

func BenchmarkUpdate(b *testing.B) {
	start := benchmarkGame(8)
	for _, tc := range []struct {
		name  string
		input controls
	}{
		{"Gravity", controls{}},
		{"Rotate", controls{rotate: clockwise}},
		{"HardDrop", controls{drop: true}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			g := start
			if tc.input.drop {
				g.rotate(clockwise)
			}
			g.fall = g.fallInterval() - frameStep
			for b.Loop() {
				frame := g
				frame.update(tc.input, frameStep)
			}
		})
	}
}

// Rebuild the startup cache once per operation, including the reusable
// canvas for glitch lettering. BenchmarkSkyChange measures drawing the tiles.
func BenchmarkSpriteCache(b *testing.B) {
	for b.Loop() {
		newFont(ivory, "")
		newFont(gold, "")
		newFont(lilac, "")
		newFont(night, gameTitle)
		newFont(titleEdgeFont.ink, gameTitle)
		newFont(dimHoldFont.ink, holdLabel)
		newFont(glitchCyanFont.ink, gameTitle)
		newFont(glitchRedFont.ink, gameTitle)
		newSpriteCanvas(glyphWidth, glyphHeight)
		newDashedGhost()
	}
}

func BenchmarkDraw(b *testing.B) {
	r := benchmarkRenderer()
	for _, tc := range []struct {
		name     string
		height   int
		clearing bool
	}{
		{"Empty", 0, false},
		{"Stack", 16, false},
		{"FourRowClear", 16, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			g := benchmarkGame(tc.height)
			if tc.clearing {
				g.update(controls{rotate: clockwise, drop: true}, frameStep)
				g.update(controls{}, clearDuration/2)
				if g.clearLeft == 0 {
					b.Fatal("expected clear animation")
				}
			}
			for b.Loop() {
				r.drawForeground(&g, nil)
			}
		})
	}
}

func BenchmarkNewDashedGhost(b *testing.B) {
	for b.Loop() {
		newDashedGhost()
	}
}

// Draw the four ghost tiles of a vertical I without moving the active piece.
func BenchmarkDrawGhost(b *testing.B) {
	s := benchmarkRenderer().field
	x := 5*cell + ghostInset
	y := (visibleRows-4)*cell + ghostInset
	for b.Loop() {
		for i := range 4 {
			s.DrawSprite(x, y+i*cell, ghostSprite, 1)
		}
	}
}

// Shift a vertical I back and forth over the well. Every move redraws all
// four ghost tiles and the active piece without advancing the fall timer.
func BenchmarkMove(b *testing.B) {
	r := benchmarkRenderer()
	g := benchmarkGame(8)
	g.rotate(clockwise)
	g.move(0, 6)
	r.draw(&g)
	dx := -1
	for b.Loop() {
		g.frame(r, controls{dx: dx}, 0)
		dx = -dx
	}
}

// One operation includes an initial full repaint and all subsequent
// incremental frames in the same two-second replay as the window test.
func BenchmarkGameplay(b *testing.B) {
	r := benchmarkRenderer()
	var g game
	for b.Loop() {
		for i := range cycle {
			replay(r, &g, i, false)
		}
	}
}

// Measure the panel and its text without repainting the playfield underneath.
func BenchmarkDrawOverlay(b *testing.B) {
	r := benchmarkRenderer()
	for _, tc := range []struct {
		name string
		g    game
	}{
		{"Help", game{paused: true, dialog: dialog{page: helpPage, row: helpRow}}},
		{"Pause", game{paused: true}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				r.drawOverlay(&tc.g)
			}
		})
	}
}

// Isolate the 5×7 sprite draws from the panel and title in the pause prompt.
func BenchmarkLabel2x(b *testing.B) {
	prompt := benchmarkRenderer().pausePanel
	center := prompt.Size().X / 2
	for b.Loop() {
		label(prompt, center, 65, 2, "MAIN MENU", ivoryFont)
	}
}

// Exercise all dynamic labels with values outside single-digit and small
// integer formatting shortcuts. Include the three panel background fills.
func BenchmarkDrawScore(b *testing.B) {
	score := benchmarkRenderer().score
	g := game{
		score: 1234567, lines: 123, clearStreak: 13, backToBack: true,
		lastAward: award{lines: 2, spin: fullSpin, points: 18000},
	}
	b.ReportAllocs()
	for b.Loop() {
		drawScore(score, &g, nil)
	}
}
