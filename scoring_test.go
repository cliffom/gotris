package main

import "testing"

func TestScoreMultiplierCap(t *testing.T) {
	g := game{lines: 200}
	g.scoreLock(1, noSpin, false)
	if g.score != 1500 {
		t.Fatalf("single at level %d scored %d, want 1500", g.level(), g.score)
	}
}

func TestScoreTable(t *testing.T) {
	for spin, scores := range map[spinType][]int{
		noSpin:   {0, 100, 300, 500, 800},
		miniSpin: {100, 200, 400},
		fullSpin: {400, 800, 1200, 1600},
	} {
		for n, base := range scores {
			g := game{lines: 19}
			g.scoreLock(n, spin, false)
			if g.score != base*2 || g.lines != 19+n {
				t.Errorf("spin %d clearing %d: got %d points and %d rows", spin, n, g.score, g.lines)
			}
		}
	}
}

func TestComboAndBackToBack(t *testing.T) {
	var g game
	for i, tc := range []struct {
		lines  int
		spin   spinType
		points int
		chain  bool
	}{
		{4, noSpin, 800, true},
		{1, miniSpin, 300 + 50, true},
		{2, fullSpin, 1800 + 100, true},
		{0, fullSpin, 400, true}, // No line resets combo only.
		{0, noSpin, 0, true},
		{1, fullSpin, 1200, true},
		{1, noSpin, 100 + 50, false},
		{4, noSpin, 800 + 100, true}, // Cross level boundary.
		{4, noSpin, 2 * (1200 + 150), true},
	} {
		before := g.score
		g.scoreLock(tc.lines, tc.spin, false)
		if g.score-before != tc.points || g.backToBack != tc.chain {
			t.Fatalf("lock %d: got %d points, back-to-back %v", i, g.score-before, g.backToBack)
		}
	}
}

func TestPerfectClear(t *testing.T) {
	for n, want := range []int{0, 900, 1500, 2300, 2800} {
		if n == 0 {
			continue
		}
		var g game
		for y := rows - n; y < rows; y++ {
			g.board[y] = row{1, 1, 1, 1, 1, 1, 1, 1, 1, 1}
		}
		g.clearRows()
		if g.score != want || !g.lastAward.perfect {
			t.Errorf("perfect clear of %d rows: got %d", n, g.score)
		}
	}
	g := game{backToBack: true, lines: 10}
	g.scoreLock(4, noSpin, true)
	if g.score != 2*(1200+3200) {
		t.Fatalf("back-to-back perfect clear: got %d", g.score)
	}
}

func TestDropPoints(t *testing.T) {
	g := gameWithT()
	g.lines = 30
	g.update(controls{}, g.fallInterval())
	g.update(controls{down: true}, 0)
	if g.score != 1 {
		t.Fatalf("one gravity step and one soft drop scored %d", g.score)
	}
	g.update(controls{drop: true}, 0)
	if g.score != 1+2*(visibleRows-4) {
		t.Fatalf("drop score at level 4: %d", g.score)
	}
}

func TestSpinDouble(t *testing.T) {
	g := gameWithT()
	g.rotate(clockwise)
	g.active = g.active.shifted(0, visibleRows-3)
	g.board[rows-3][3] = 2
	g.board[rows-2] = row{2, 2, 2, 0, 0, 0, 2, 2, 2, 1}
	g.board[rows-1] = row{2, 2, 2, 2, 0, 2, 2, 2, 2, 1}
	g.update(controls{rotate: clockwise}, 0)
	g.update(controls{dx: 1}, 0)      // Failed movement preserves the rotation.
	g.update(controls{drop: true}, 0) // Already grounded.
	g.update(controls{}, clearDuration)
	if g.score != 1200 || g.lines != 2 || g.lastAward.spin != fullSpin || !g.backToBack {
		t.Fatalf("expected T-spin double, got %+v", g.lastAward)
	}
}

func TestFifthKickUpgradesMini(t *testing.T) {
	g := gameWithT()
	g.active = g.active.shifted(0, 4)
	for _, p := range []point{{3, 4}, {2, 6}, {4, 6}, {2, 8}, {3, 9}} {
		g.board[hiddenRows+p.y][p.x] = 2
	}
	g.update(controls{rotate: clockwise}, 0)
	if g.lastKick != 5 || g.active.origin != (point{2, hiddenRows + 6}) {
		t.Fatal("expected fifth SRS test to place T in the slot")
	}
	mini := g
	mini.lastKick = 1
	mini.update(controls{drop: true}, 0)
	g.update(controls{drop: true}, 0)
	if mini.score != 100 || g.score != 400 {
		t.Fatalf("mini scored %d, fifth kick scored %d", mini.score, g.score)
	}
}

func TestSpinRequiresLastSuccessfulRotation(t *testing.T) {
	g := gameWithT()
	g.rotate(clockwise)
	// The vertical T fits against the left wall. Its final position has
	// three occupied corners but the drop is the last successful action.
	g.active = g.active.shifted(-4, 0)
	g.board[rows-1][1] = 2
	g.update(controls{drop: true}, 0)
	if g.score != 2*(visibleRows-3) || g.lastAward.spin != noSpin {
		t.Fatalf("a moving hard drop should cancel spin credit, got %d", g.score)
	}
	for _, c := range []controls{{dx: 1}, {down: true}, {}, {hold: true}} {
		g := gameWithT()
		g.rotate(clockwise)
		g.update(c, g.fallInterval()/2)
		if c == (controls{}) {
			g.update(c, g.fallInterval()/2)
		}
		if g.lastKick != 0 {
			t.Fatalf("stale rotation after %+v", c)
		}
	}
}

func TestSpinCorners(t *testing.T) {
	for facing := range 4 {
		g := gameWithT()
		g.active = g.active.shifted(0, 5)
		for range facing + 4 {
			g.rotate(clockwise)
		}
		// In each orientation, fill both rear corners and one front corner.
		corners := [...]point{{3, 5}, {5, 5}, {5, 7}, {3, 7}}
		for i := range 2 {
			p := corners[(facing+2+i)%4]
			g.board[hiddenRows+p.y][p.x] = 1
		}
		if g.tSpin() != noSpin {
			t.Fatalf("two corners counted as a spin in facing %d", facing)
		}
		p := corners[facing]
		g.board[hiddenRows+p.y][p.x] = 1
		if g.tSpin() != miniSpin {
			t.Fatalf("expected mini in facing %d", facing)
		}
		p = corners[(facing+1)%4]
		g.board[hiddenRows+p.y][p.x] = 1
		if g.tSpin() != fullSpin {
			t.Fatalf("expected full spin in facing %d", facing)
		}
	}
}
