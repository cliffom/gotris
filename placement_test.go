package main

import (
	"testing"
	"time"
)

func TestLandingBetweenFrames(t *testing.T) {
	g := gameWithT()
	g.lines = 140
	g.active = g.landing().shifted(0, -1)
	g.update(controls{}, g.fallInterval()+5*time.Millisecond)
	g.update(controls{}, 494*time.Millisecond)
	if g.board != [rows]row{} {
		t.Fatal("piece locked before 500 ms")
	}
	g.update(controls{}, time.Millisecond)
	if g.board == [rows]row{} {
		t.Fatal("missed the partial frame after touchdown")
	}
}

func TestSquareRotatesInPlaceForLockDelay(t *testing.T) {
	g := game{active: shapeO.piece().shifted(3, rows-2), next: nextQueue{shapeT}}
	start := g.active
	g.update(controls{}, 490*time.Millisecond)
	g.update(controls{rotate: clockwise}, 0)
	g.update(controls{}, 20*time.Millisecond)
	if g.active != start || g.placement.moves != 1 || g.placement.elapsed != 20*time.Millisecond {
		t.Fatal("O rotation should reset the timer without moving the square")
	}
}

func TestLockDelayResets(t *testing.T) {
	for _, action := range []controls{{dx: 1}, {rotate: clockwise}, {rotate: counterclockwise}} {
		g := gameWithT()
		g.active = g.landing()
		g.update(controls{}, 499*time.Millisecond)
		g.update(action, time.Millisecond)
		g.update(controls{}, 499*time.Millisecond)
		if g.placement.moves != 1 || g.board != [rows]row{} {
			t.Fatalf("%+v did not grant a fresh lock delay", action)
		}
		g.update(controls{}, time.Millisecond)
		if g.board == [rows]row{} || g.placement != (placement{lowestY: hiddenRows - 1}) {
			t.Fatal("expected lock and a fresh counter on the next piece")
		}
	}
}

func TestBlockedAdjustmentsDoNotExtendLock(t *testing.T) {
	g := gameWithT()
	g.active = g.active.shifted(-3, 0)
	g.board[hiddenRows-1][0] = 2
	g.board[hiddenRows+2] = row{2, 2, 2, 2}
	g.update(controls{}, 499*time.Millisecond)
	g.update(controls{dx: -1, rotate: clockwise}, time.Millisecond)
	if g.board[hiddenRows][1] != 1 {
		t.Fatal("blocked movement and rotation should not reset lock delay")
	}
}

func TestFifteenthAdjustmentLocks(t *testing.T) {
	g := gameWithT()
	g.active = g.landing()
	for range 7 {
		g.update(controls{dx: 1}, 0)
		g.update(controls{dx: -1}, 0)
	}
	if g.placement.moves != 14 || g.board != [rows]row{} {
		t.Fatal("should still be movable after 14 adjustments")
	}
	turn := g
	turn.update(controls{rotate: clockwise}, 0)
	if turn.board[rows-1][3] != 1 || turn.board[rows-2][3] != 1 {
		t.Fatal("a grounded floor kick on turn 15 should lock immediately")
	}
	g.update(controls{dx: 1, rotate: clockwise}, 0)
	if g.board[rows-1] != (row{0, 0, 0, 0, 1, 1, 1}) {
		t.Fatal("move 15 should lock before processing a simultaneous turn")
	}
}

func TestMoveLimitOffLedge(t *testing.T) {
	g := gameWithT()
	g.active = g.active.shifted(0, 10)
	g.board[hiddenRows+12][3] = 2
	g.board[hiddenRows+13][6] = 2
	for range 7 {
		g.update(controls{dx: -1}, 0)
		g.update(controls{dx: 1}, 0)
	}
	g.update(controls{dx: 1}, 0)
	if g.grounded() || g.placement.moves != 15 {
		t.Fatal("move 15 off a ledge must not lock in the air")
	}
	back := g
	back.update(controls{dx: -1}, 0)
	if back.board[hiddenRows+11][3] != 1 {
		t.Fatal("returning to the same ledge must lock immediately")
	}
	g.update(controls{down: true}, 0)
	if !g.grounded() || g.placement.moves != 0 || g.active.origin.y != hiddenRows+11 {
		t.Fatal("falling to a new low must restore all 15 moves")
	}
	g.update(controls{dx: 1}, 0)
	if g.placement.moves != 1 {
		t.Fatal("expected a fresh move budget on the lower ledge")
	}
}

func TestPlacementPauseAndHold(t *testing.T) {
	g := gameWithT()
	g.active = g.landing()
	g.update(controls{dx: 1}, 0)
	g.update(controls{}, 400*time.Millisecond)
	before := g.placement
	g.update(controls{pause: true}, 0)
	g.update(controls{rotate: clockwise}, time.Second)
	g.update(controls{pause: true}, 0)
	if g.placement != before {
		t.Fatal("pause should freeze placement")
	}
	g.update(controls{hold: true}, 0)
	if g.placement != (placement{lowestY: hiddenRows - 1}) {
		t.Fatal("held replacement inherited placement state")
	}
}
