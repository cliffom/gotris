package main

import (
	"slices"
	"testing"
	"time"
)

func expectedEntry(kind shape) piece {
	p := kind.piece()
	return p.shifted((cols-p.size)/2, hiddenRows-1)
}

func TestSevenBagAndPreview(t *testing.T) {
	g := newGame()
	for range 2 {
		for bag := range 100 {
			unseen := [...]shape{shapeI, shapeJ, shapeL, shapeO, shapeS, shapeT, shapeZ}
			for i := range unseen {
				preview := g.next
				if g.ready {
					g.update(controls{start: true}, 0)
				} else {
					// Keep the board empty so the test can play through many bags.
					g.board = [rows]row{}
					g.update(controls{drop: true}, 0)
				}
				if g.active != expectedEntry(preview[0]) || !slices.Equal(g.next[:previewCount-1], preview[1:]) {
					t.Fatalf("bag %d, draw %d did not advance the preview by one", bag, i)
				}
				index := slices.Index(unseen[:], preview[0])
				if index < 0 || preview[0] == empty {
					t.Fatalf("bag %d, draw %d repeated or invalid shape: %+v", bag, i, preview)
				}
				unseen[index] = empty
			}
		}
		g.update(controls{drop: true}, 0)
		g.update(controls{restart: true}, 0)
		assertReset(t, g)
	}
}

func assertReset(t *testing.T, g game) {
	t.Helper()
	if !g.ready || g.bag.remaining != len(allShapes)-previewCount || slices.Contains(g.next[:], empty) {
		t.Fatal("expected a fresh bag with a full preview queue")
	}
	if g != (game{ready: true, bag: g.bag, next: g.next}) {
		t.Fatal("expected a clean start screen")
	}
}

// Use fixed shapes for tests that depend on a specific board layout.
func gameWithT() game {
	return game{active: shapeT.piece().shifted(3, hiddenRows), next: nextQueue{shapeS}}
}

func TestFocusReturn(t *testing.T) {
	interrupt := controls{interrupted: true}
	for _, g := range []game{newGame(), {over: true}, {paused: true}, {paused: true, dialog: dialog{page: helpPage, row: helpRow}}} {
		before := g
		if events := g.update(interrupt, frameStep); g != before || events != (gameEvents{}) {
			t.Fatalf("focus return changed inactive game %+v: %+v", before, events)
		}
	}
	for _, clearing := range []bool{false, true} {
		g := benchmarkGame(8)
		if clearing {
			g.update(controls{rotate: clockwise, drop: true}, frameStep)
		}
		before := g
		want := before
		want.paused = true
		if events := g.update(interrupt, frameStep); g != want || events != (gameEvents{paused: true}) {
			t.Fatalf("focus return should only pause (clearing=%t): %+v", clearing, events)
		}
		if events := g.update(controls{interrupted: true, pause: true}, frameStep); g != want || events != (gameEvents{}) {
			t.Fatal("another interruption must not resume play")
		}
		if events := g.update(controls{pause: true}, frameStep); g != before || !events.resumed {
			t.Fatal("explicit resume should restore the pre-interruption game")
		}
	}
}

func TestHoldAndSwap(t *testing.T) {
	g := newGame()
	first := g.next[0]
	g.update(controls{start: true}, 0)
	queue := g.next
	g.update(controls{rotate: clockwise, dx: 1}, 500*time.Millisecond)
	g.update(controls{hold: true}, 0)
	if g.held != first || g.active != expectedEntry(queue[0]) ||
		!slices.Equal(g.next[:previewCount-1], queue[1:]) || g.next[previewCount-1] == empty || g.fall != 0 {
		t.Fatal("first hold should store the original shape and advance the queue once")
	}
	afterHold := g
	g.update(controls{hold: true}, 0)
	if g != afterHold {
		t.Fatal("cannot hold again before locking")
	}
	g.update(controls{drop: true}, 0)
	next, bag := g.next, g.bag
	g.update(controls{hold: true}, 0)
	if g.held != queue[1] || g.active != expectedEntry(first) ||
		g.next != next || g.bag != bag || !g.holdUsed {
		t.Fatal("swap should restore the held piece without advancing the queue")
	}
	g.update(controls{restart: true}, 0)
	assertReset(t, g)
}

func TestBlockedHold(t *testing.T) {
	g := gameWithT()
	g.held = shapeO
	g.active = g.active.shifted(0, 5)
	g.board[spawnY][4] = 1
	g.update(controls{hold: true}, 0)
	if !g.over || g.board[spawnY][4] != 1 {
		t.Fatal("a blocked swap should end the game without overwriting the stack")
	}
}

func TestMarathonSpeed(t *testing.T) {
	// Expected per-row times rounded to the nearest microsecond.
	micros := [...]int{
		1000000, 793000, 617796, 472729, 355197,
		262004, 189677, 134735, 93882, 64152,
		42976, 28218, 18153, 11439, 7059,
	}
	for lines := 0; lines <= 160; lines++ {
		g := game{lines: lines}
		level := 1 + lines/10
		want := time.Duration(micros[min(level, len(micros))-1]) * time.Microsecond
		if g.level() != level || g.fallInterval().Round(time.Microsecond) != want {
			t.Fatalf("%d rows: got level %d at %v, want level %d at %v", lines, g.level(), g.fallInterval(), level, want)
		}
	}
}

func TestFastGravity(t *testing.T) {
	g := gameWithT()
	g.lines = 140
	g.board[hiddenRows+7][4] = 2
	step := g.fallInterval()
	g.update(controls{}, 3*step-time.Nanosecond)
	if g.active.origin.y != hiddenRows+2 {
		t.Fatal("expected two whole rows in one frame")
	}
	g.update(controls{}, time.Nanosecond)
	if g.active.origin.y != hiddenRows+3 {
		t.Fatal("lost fractional fall time between frames")
	}
	g.update(controls{}, 10*step)
	if g.active.origin.y != hiddenRows+5 || g.fall != 0 || g.board[hiddenRows+6][4] != 0 {
		t.Fatal("fast gravity should stop at the stack and start the lock delay")
	}
}

func TestDownRespectsLockDelay(t *testing.T) {
	for _, lines := range []int{0, 10, 100, 140} {
		g := gameWithT()
		g.lines = lines
		g.board[hiddenRows+3][4] = 2
		g.update(controls{down: true}, 0) // Land on the stack.
		g.update(controls{down: true}, 500*time.Millisecond-time.Nanosecond)
		if g.board[hiddenRows+2][4] != 0 || g.active.origin.y != hiddenRows+1 {
			t.Fatalf("Down locked early at %d rows", lines)
		}
		g.update(controls{down: true}, time.Nanosecond)
		if g.board[hiddenRows+2][4] != 1 || g.board[hiddenRows+3][4] != 2 {
			t.Fatalf("expected lock at 500 ms after %d rows", lines)
		}
	}
}

func TestSlideOntoAndOffStack(t *testing.T) {
	g := gameWithT()
	g.board[hiddenRows+2][6] = 2
	g.update(controls{}, 990*time.Millisecond)
	g.update(controls{dx: 1}, 10*time.Millisecond)
	g.update(controls{}, 499*time.Millisecond)
	if g.board[hiddenRows+1][5] != 0 || g.active.origin != (point{4, hiddenRows}) {
		t.Fatal("sliding onto a stack should allow the full lock delay")
	}
	g.update(controls{dx: -1}, time.Millisecond)
	g.update(controls{}, 999*time.Millisecond)
	if g.active.origin != (point{3, hiddenRows + 1}) || g.board[hiddenRows+1][5] != 0 {
		t.Fatal("sliding off the stack should let the piece keep falling")
	}
}

func TestFloorDelayAndHardDrop(t *testing.T) {
	g := gameWithT()
	g.active = g.landing().shifted(0, -1)
	g.update(controls{}, time.Second)
	g.update(controls{down: true, dx: 1}, 55*time.Millisecond)
	if g.board != [rows]row{} || g.active.origin.x != 4 {
		t.Fatal("piece should still be movable after touching the floor")
	}
	g.update(controls{drop: true}, 0)
	if g.board[rows-1][5] != 1 {
		t.Fatal("a hard drop should lock immediately")
	}
}

func TestHelpPreservesGame(t *testing.T) {
	playing := benchmarkGame(8)
	playing.fall = 250 * time.Millisecond
	clearing := benchmarkGame(16)
	clearing.update(controls{rotate: clockwise, drop: true}, frameStep)
	for name, initial := range map[string]game{
		"playing": playing, "clearing": clearing,
	} {
		t.Run(name, func(t *testing.T) {
			g := initial
			g.update(controls{pause: true}, 0)
			g.dialog.row = helpRow
			g.update(controls{menu: menuAccept}, time.Second)
			if !g.paused || !g.dialog.showingHelp() {
				t.Fatal("help did not open")
			}
			g.update(controls{}, time.Second)
			g.update(controls{start: true, drop: true, hold: true}, time.Second)
			g.update(controls{menu: menuBack}, time.Second)
			if !g.paused || g.dialog != (dialog{row: helpRow}) {
				t.Fatal("closing Help should restore the pause menu selection")
			}
			g.update(controls{pause: true}, time.Second)
			if g != initial {
				t.Fatal("closing help should restore the original game and timers")
			}
		})
	}
}

func TestCycleSky(t *testing.T) {
	g := newGame()
	initial := g
	for i, want := range []scenery{moonlight, aurora, sunrise, glitch, sunset} {
		g.update(controls{cycleSky: true}, frameStep)
		if got := g.scenery(); got != want {
			t.Fatalf("press %d: got scene %d, want %d", i+1, got, want)
		}
	}
	if g != initial {
		t.Fatal("cycling through all skies changed the starting game")
	}

	g = benchmarkGame(8)
	g.lines = 29
	normal := g
	g.update(controls{cycleSky: true, rotate: clockwise, drop: true}, frameStep)
	normal.update(controls{rotate: clockwise, drop: true}, frameStep)
	normal.sceneOffset = 1
	if g != normal || g.scenery() != moonlight {
		t.Fatal("cycling the sky interfered with the drop")
	}
	g.update(controls{}, clearDuration)
	if g.level() != 4 || g.scenery() != aurora {
		t.Fatal("automatic scenery did not advance from the selected sky")
	}
	g.update(controls{restart: true}, frameStep)
	if g.scenery() != sunset {
		t.Fatal("restart should restore the original sunset")
	}
}

func TestStartRequiresEnter(t *testing.T) {
	g := newGame()
	assertReset(t, g)
	initial := g
	g.update(controls{}, 5*time.Second)
	g.update(controls{dx: 1, rotate: clockwise, down: true, drop: true, hold: true}, time.Second)
	g.update(controls{pause: true}, time.Second)
	if g != initial {
		t.Fatal("game advanced before Enter")
	}
	g.update(controls{start: true, drop: true}, time.Second)
	if g.ready || g.active != expectedEntry(initial.next[0]) || g.board != [rows]row{} || g.fall != 0 {
		t.Fatal("Enter should spawn the first piece at the top without dropping it")
	}
}

func TestDoubleClear(t *testing.T) {
	g := gameWithT()
	g.rotate(clockwise)
	g.rotate(clockwise)
	g.board[rows-3] = row{4, 4}
	g.board[rows-2] = row{4, 2, 2, 0, 0, 0, 6, 3, 3, 1}
	g.board[rows-1] = row{2, 2, 5, 5, 0, 6, 6, 7, 7, 1}
	wantRow, next := g.board[rows-3], g.next[0]
	g.update(controls{drop: true}, 0)
	if g.clearLeft != clearDuration || !g.board[rows-1].full() || !g.board[rows-2].full() {
		t.Fatal("both rows should stay visible for the animation")
	}
	locked := g
	g.update(controls{drop: true, dx: -1, rotate: clockwise, hold: true}, clearDuration-time.Millisecond)
	if g.board != locked.board || g.active != locked.active || g.lines != 0 || g.score != locked.score {
		t.Fatal("board or score changed before the animation finished")
	}
	g.update(controls{}, time.Millisecond)
	if g.lines != 2 || g.score != 300+2*(visibleRows-3) {
		t.Fatalf("got %d rows and %d points", g.lines, g.score)
	}
	var want [rows]row
	want[rows-1] = wantRow
	if g.board != want || g.active != expectedEntry(next) || g.over || g.ready {
		t.Fatal("expected surviving row at the bottom and preview piece in play")
	}
}

func TestSingleClearPauseAndReset(t *testing.T) {
	g := gameWithT()
	g.board[rows-1] = row{2, 2, 5, 0, 0, 0, 6, 7, 7, 1}
	g.update(controls{drop: true}, 0)
	g.update(controls{}, clearDuration/2)
	g.update(controls{pause: true}, 0)
	g.update(controls{}, time.Second)
	if g.clearLeft != clearDuration/2 {
		t.Fatal("pausing should freeze the animation")
	}
	reset := g
	reset.update(controls{restart: true}, 0)
	assertReset(t, reset)
	g.update(controls{pause: true}, 0)
	g.update(controls{}, clearDuration)
	if g.clearLeft != 0 || g.lines != 1 || g.score != 100+2*(visibleRows-2) || g.board[rows-1] != (row{0, 0, 0, 0, 1}) {
		t.Fatal("expected a single clear and the top of the piece to settle")
	}
}

func TestRotationDirections(t *testing.T) {
	for _, tc := range []struct {
		turn  rotation
		wantX int
	}{{clockwise, 2}, {counterclockwise, 0}} {
		g := gameWithT()
		start := g.active
		g.update(controls{rotate: tc.turn}, 0)
		if g.active.blocks[0] != (point{tc.wantX, 1}) {
			t.Fatalf("turn %d moved the top center block the wrong way", tc.turn)
		}
		g.update(controls{rotate: -tc.turn}, 0)
		if g.active != start {
			t.Fatal("opposite turns should restore the original piece")
		}

		g.board[hiddenRows-1][3], g.board[hiddenRows-1][5] = 2, 2
		g.board[hiddenRows+2] = row{0, 2, 2, 2, 2, 2, 2, 2, 2, 1}
		g.update(controls{rotate: tc.turn}, 0)
		if g.active != start {
			t.Fatal("a blocked turn should leave the piece in place")
		}

		g = game{active: shapeI.piece()}
		g.rotate(clockwise)
		g.active = g.active.shifted(-2, 0) // Vertical bar against the left wall.
		g.update(controls{rotate: tc.turn}, 0)
		if !g.fits(g.active) || g.active.origin.x != 0 {
			t.Fatal("the bar should shift away from the wall to turn")
		}
	}
}

func TestSRSFloorKicks(t *testing.T) {
	for _, tc := range []struct {
		shape piece
		turn  rotation
		shift point
	}{
		{shapeT.piece(), clockwise, point{-1, -1}},
		{shapeT.piece(), counterclockwise, point{1, -1}},
		{shapeI.piece(), clockwise, point{1, -2}},
		{shapeI.piece(), counterclockwise, point{-1, -2}},
	} {
		g := game{active: tc.shape.shifted(3, 0)}
		g.active = g.landing()
		want := g.active.shifted(tc.shift.x, tc.shift.y).origin
		g.rotate(tc.turn)
		if g.active.origin != want || !g.fits(g.active) {
			t.Errorf("shape %d turn %d: got origin %v, want %v", tc.shape.kind, tc.turn, g.active.origin, want)
		}
	}
}

func TestSRSKickOrder(t *testing.T) {
	g := gameWithT()
	g.active = g.active.shifted(0, 4)
	g.board[hiddenRows+6][4] = 2 // Block the basic turn but allow both leftward kicks.
	g.rotate(clockwise)
	if g.active.origin != (point{2, hiddenRows + 4}) || g.active.facing != 1 {
		t.Fatal("0 -> R should try left before up and left")
	}
	// Block R -> 0 in place and to the right. The original obstacle
	// already blocks the down-right test.
	g.board[hiddenRows+5][2] = 2
	g.board[hiddenRows+4][4] = 2
	if !g.fits(g.active) {
		t.Fatal("obstacles overlap the rotated T")
	}
	g.rotate(counterclockwise)
	if g.active.origin != (point{2, hiddenRows + 2}) || g.active.facing != 0 {
		t.Fatal("R -> 0 should kick up two rows")
	}
}

func TestSRSSquareStaysInPlace(t *testing.T) {
	start := shapeO.piece().shifted(0, rows-2)
	g := game{active: start}
	for _, turn := range []rotation{clockwise, counterclockwise} {
		g.rotate(turn)
		if g.active != start {
			t.Fatal("rotating O should leave it in place")
		}
	}
}

func TestPieces(t *testing.T) {
	for _, kind := range allShapes {
		p := kind.piece()
		g := game{active: p.shifted(3, 3), next: nextQueue{shapeT}}
		start := g.active
		for _, turn := range []rotation{clockwise, counterclockwise} {
			for range 4 {
				g.rotate(turn)
			}
			if g.active != start {
				t.Errorf("piece %d did not rotate back to its starting position", p.kind)
			}
		}
		for range 4 {
			trial := g
			for trial.move(-1, 0) {
			}
			if !trial.fits(trial.active) || trial.move(-1, 0) {
				t.Fatalf("piece %d crossed the wall", p.kind)
			}
			landing := trial.landing()
			if !trial.fits(landing) || trial.fits(landing.shifted(0, 1)) {
				t.Fatalf("invalid landing for piece %d", p.kind)
			}
			trial.update(controls{drop: true}, 0)
			for i := range landing.blocks {
				b := landing.position(i)
				if trial.board[b.y][b.x] != p.kind {
					t.Fatalf("piece %d did not lock at its preview", p.kind)
				}
			}
			g.rotate(clockwise)
		}
	}
}

func TestGravityPauseAndCollision(t *testing.T) {
	g := gameWithT()
	g.update(controls{down: true}, 0)
	if g.active.origin.y != hiddenRows+1 {
		t.Fatal("down should move immediately")
	}
	g.update(controls{pause: true}, 0)
	paused := g
	g.update(controls{dx: 1, drop: true, hold: true}, time.Second)
	if !g.paused || g != paused {
		t.Fatal("game advanced while paused")
	}
	g.update(controls{pause: true}, 0)
	g.update(controls{}, time.Second)
	if g.active.origin.y != hiddenRows+2 {
		t.Fatal("gravity did not resume")
	}
	g.board[hiddenRows+4][4] = 2
	g.update(controls{}, time.Second)
	if g.board[hiddenRows+4][4] != 2 || g.board[hiddenRows+3][4] != 1 {
		t.Fatal("piece should lock after the lock delay on the stack")
	}
}

func TestGameOverAndRestart(t *testing.T) {
	g := gameWithT()
	g.update(controls{dx: -1}, 0)
	g.board[spawnY][5] = 1
	g.update(controls{drop: true}, 0)
	if !g.over {
		t.Fatal("expected a blocked spawn to end the game")
	}
	final := g
	g.update(controls{drop: true}, time.Second)
	if final != g {
		t.Fatal("game advanced after game over")
	}
	g.update(controls{restart: true}, 0)
	assertReset(t, g)
}

func TestBagRefillAllocations(t *testing.T) {
	var bag pieceBag
	if got := testing.AllocsPerRun(100, func() {
		for range allShapes {
			bag.draw()
		}
	}); got != 0 {
		t.Fatalf("drawing a full bag allocated %g objects", got)
	}
}
