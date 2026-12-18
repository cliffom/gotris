package main

import "testing"

func TestPlayfieldEntry(t *testing.T) {
	var g game
	if len(g.board) != 40 || len(g.board[0]) != 10 || hiddenRows != 20 || visibleRows != 20 {
		t.Fatal("expected ten columns and twenty rows on either side of the skyline")
	}
	for _, kind := range allShapes {
		g.enter(kind)
		wantX := 3
		if kind == shapeO {
			wantX = 4
		}
		if g.active.origin != (point{wantX, 19}) || g.score != 0 || g.over {
			t.Fatalf("unexpected entry for shape %d at %v", kind, g.active.origin)
		}
		// An obstruction in the original spawn cells matters even when
		// the position after the free step would have been clear.
		b := g.active.position(0)
		for i := range g.active.blocks {
			if top := g.active.position(i); top.y < b.y {
				b = top
			}
		}
		g.board[b.y-1][b.x] = 2
		g.enter(kind)
		if !g.over {
			t.Fatalf("shape %d skipped the spawn collision check", kind)
		}
		g.board = [rows]row{}
	}
}

func TestBlockedEntryStep(t *testing.T) {
	g := newGame()
	g.board[hiddenRows][3] = 2
	g.next[0] = shapeT
	g.update(controls{start: true}, 0)
	if g.over || g.active.origin.y != hiddenRows-2 {
		t.Fatal("a blocked entry step should leave the piece in the buffer")
	}
	escape := g
	escape.update(controls{dx: 1, down: true}, 0)
	if escape.over || escape.active.origin.y != hiddenRows-1 {
		t.Fatal("piece could not slide off the stack into view")
	}
	g.update(controls{}, lockDelay)
	if !g.over {
		t.Fatal("locking entirely in the buffer should end the game")
	}
}

func TestPartialLockAndClear(t *testing.T) {
	g := game{active: shapeO.piece().shifted(0, hiddenRows-1), next: nextQueue{shapeT}}
	g.board[hiddenRows+1][0] = 4
	partial := g
	partial.update(controls{drop: true}, 0)
	if partial.over || partial.board[hiddenRows-1][0] != 3 || partial.board[hiddenRows][0] != 3 {
		t.Fatal("a partially visible piece should lock across the skyline")
	}

	g.board[hiddenRows] = row{0, 0, 2, 2, 2, 2, 2, 2, 2, 2}
	g.update(controls{drop: true}, 0)
	g.update(controls{}, clearDuration)
	if g.over || g.lines != 1 || g.board[hiddenRows] != (row{3, 3}) || g.board[hiddenRows-1] != (row{}) {
		t.Fatal("clearing the top visible row should pull hidden blocks into view")
	}
}

func TestRotationAboveSkyline(t *testing.T) {
	g := gameWithT()
	g.board[hiddenRows+2][3], g.board[hiddenRows+2][4] = 1, 1
	g.update(controls{rotate: clockwise}, 0)
	if g.lastKick != 3 || g.active.origin != (point{2, hiddenRows - 1}) {
		t.Fatal("expected the third SRS test to kick into the buffer")
	}
}
