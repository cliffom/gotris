package main

import (
	"bytes"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func TestVersusBags(t *testing.T) {
	m := newMatch(noCPU)
	a, b := &m.players[0], &m.players[1]
	if *a != *b || !a.ready {
		t.Fatal("players should see identical starting queues")
	}
	// Draw well ahead on one side, across multiple shuffles.
	var want [70]shape
	for i := range want {
		want[i] = a.bag.draw()
	}
	for i, kind := range want {
		if b.bag.draw() != kind {
			t.Fatalf("piece %d depends on opponent's speed", i)
		}
	}
}

func TestVersusGarbage(t *testing.T) {
	m := match{players: [2]game{benchmarkGame(4), benchmarkGame(0)}}
	clearFour := controls{rotate: clockwise, drop: true}
	before := m.players[1]
	m.update([2]controls{clearFour}, 0)
	before.incoming = 4
	if m.sent != [2]int{4, 0} || m.players[1] != before {
		t.Fatal("a quad should queue four rows without disturbing the opponent")
	}
	m.update([2]controls{}, clearDuration)
	if m.players[0].lines != 4 || m.players[1].incoming != 4 {
		t.Fatal("collapse changed the attack")
	}
	m.update([2]controls{{}, {hold: true}}, 0)
	b := &m.players[1]
	if b.incoming != 4 || b.board != [rows]row{} {
		t.Fatal("Hold should not trigger garbage")
	}
	m.update([2]controls{{}, {drop: true}}, 0)
	if b.incoming != 0 || b.board[rows-5][4] != shapeO || !b.fits(b.active) {
		t.Fatal("stack should rise after the lock and before entry")
	}
	line := b.board[rows-1]
	holes := 0
	for _, kind := range line {
		if kind == empty {
			holes++
		} else if kind != garbage {
			t.Fatalf("unexpected garbage cell %d", kind)
		}
	}
	if holes != 1 {
		t.Fatalf("garbage has %d holes", holes)
	}
	for _, r := range b.board[rows-4:] {
		if r != line {
			t.Fatal("a delivery should have a single open column")
		}
	}
}

func TestVersusCancellation(t *testing.T) {
	drop := controls{rotate: clockwise, drop: true}
	for _, tc := range []struct {
		left, right int
		pending     int // Rows already due on the left.
		sent, want  [2]int
	}{
		{1, 1, 2, [2]int{}, [2]int{2, 0}},
		{2, 2, 0, [2]int{}, [2]int{}},
		{2, 3, 0, [2]int{0, 1}, [2]int{1, 0}},
		{4, 2, 2, [2]int{1, 0}, [2]int{0, 1}},
		{3, 0, 4, [2]int{}, [2]int{2, 0}},
		{0, 4, 0, [2]int{0, 4}, [2]int{4, 0}},
	} {
		m := match{players: [2]game{benchmarkGame(tc.left), benchmarkGame(tc.right)}}
		m.players[0].incoming = tc.pending
		m.update([2]controls{drop, drop}, 0)
		for i, lines := range [2]int{tc.left, tc.right} {
			if (m.pose(i).face == cheering) != (lines > 0) {
				t.Errorf("%+v: player %d should celebrate only their own clears", tc, i+1)
			}
		}
		m.update([2]controls{}, clearDuration)
		got := [2]int{m.players[0].incoming, m.players[1].incoming}
		if got != tc.want || m.sent != tc.sent {
			t.Errorf("%+v: pending %v, sent %v", tc, got, m.sent)
		}
	}
}

func TestVersusReactions(t *testing.T) {
	m := match{players: [2]game{benchmarkGame(1), benchmarkGame(15)}, cpu: medium}
	b := &m.players[1]
	b.incoming = 2
	if m.pose(1).face != openEyes {
		t.Fatal("falling pieces, pending garbage and the sixth row should not trigger nerves")
	}
	b.board[hiddenRows+4][0] = shapeZ
	if m.pose(1).face != nervous || m.pose(0).face != openEyes {
		t.Fatal("a locked cell in the fifth row should worry only that player")
	}

	drop := controls{rotate: clockwise, drop: true}
	m.update([2]controls{drop}, frameStep)
	if m.pose(0).face != cheering || m.pose(1).face != nervous || m.players[0].lines != 0 {
		t.Fatal("a single should start the cheer on the first flash, before scoring")
	}
	m.update([2]controls{}, 140*time.Millisecond)
	jump := m.pose(0)
	if jump.dy >= 0 {
		t.Fatal("expected the celebrating gopher to jump")
	}
	for _, c := range []controls{{pause: true}, {}, {menu: menuDown}, {menu: menuDown}, {menu: menuAccept}, {}, {menu: menuBack}, {pause: true}} {
		m.update([2]controls{c}, time.Second)
		if m.pose(0) != jump {
			t.Fatal("pause or help advanced the celebration")
		}
	}
	m.update([2]controls{}, cheerDuration-140*time.Millisecond)
	if m.pose(0).face != openEyes || m.pose(1).face != nervous {
		t.Fatal("the cheer should expire without restarting on collapse")
	}
	m.update([2]controls{{}, drop}, frameStep)
	if m.pose(1).face != cheering {
		t.Fatal("a clear should temporarily override the high stack warning")
	}
	m.update([2]controls{}, cheerDuration)
	if b.lines != 4 || m.pose(1).face != openEyes {
		t.Fatal("the computer should settle down when the stack drops out of danger")
	}
}

func TestVersusFinishAndRestart(t *testing.T) {
	for _, losers := range [][2]bool{{true, false}, {false, true}, {true, true}} {
		m := match{players: [2]game{benchmarkGame(0), benchmarkGame(0)}, cpu: hard}
		for i, loses := range losers {
			if loses {
				m.players[i].incoming = rows + 1
			}
		}
		drop := controls{drop: true}
		e := m.update([2]controls{drop, drop}, frameStep)
		if !e.gameOver || [2]bool{m.players[0].over, m.players[1].over} != losers {
			t.Fatalf("top-outs %v: both sides must finish the tick", losers)
		}
		for i, loses := range losers {
			want := cheering
			if loses {
				want = knockedOut
			}
			if m.pose(i).face != want {
				t.Fatalf("top-outs %v: wrong expression for player %d", losers, i+1)
			}
		}
		frozen := m
		if e := m.update([2]controls{drop, drop}, time.Second); e != (gameEvents{}) || m != frozen {
			t.Fatal("finished match kept running")
		}
		m.update([2]controls{{mute: true}, {restart: true}}, 0)
		if m.cpu != hard || m.over() || !m.players[0].ready || !m.players[0].muted ||
			m.players[0].next[0] == m.players[1].next[0] || m.sent != [2]int{} {
			t.Fatal("restart should keep difficulty and mute, and deal different opening pieces")
		}
	}
}

func TestComputerPlaysThroughControls(t *testing.T) {
	g := benchmarkGame(4)
	g.incoming = 2
	m := match{players: [2]game{benchmarkGame(0), g}, cpu: medium}
	var bot computer
	turned := false
	for tick := range 2 * updateHz {
		before := m
		c := bot.read(&m.players[1], frameStep, m.cpu)
		if m != before {
			t.Fatal("planning changed the live game")
		}
		if c.rotate != 0 {
			turned = true
		}
		m.update([2]controls{{}, c}, frameStep)
		if c.drop {
			if !turned || tick == 0 || m.players[1].clearLeft != clearDuration || m.players[0].incoming != 2 {
				t.Fatal("expected a paced vertical I drop, cancelling two rows and sending two")
			}
			return
		}
	}
	t.Fatal("computer never dropped its piece")
}

func TestHardComputerAvoidsImmediateTopOut(t *testing.T) {
	// Neither well fits the next O. A vertical I buys another turn and
	// lets the computer use Hold instead of losing on the current drop.
	g := game{next: nextQueue{shapeO, shapeI, shapeT, shapeJ, shapeL, shapeZ}}
	for y := hiddenRows; y < rows; y++ {
		g.board[y] = row{garbage, garbage, garbage, garbage, empty, garbage, garbage, garbage, empty, garbage}
	}
	g.enter(shapeI)
	var bot computer
	for tick := range updateHz {
		dt := tickDuration(tick)
		event := g.update(bot.read(&g, dt, hard), dt)
		if g.over {
			t.Fatal("Hard chose an immediate top-out with a vertical I placement available")
		}
		if event.hardDropped {
			if g.active.kind != shapeO || g.holdUsed || g.board[rows-1][4] != shapeI {
				t.Fatal("expected a vertical I in the well and Hold available for the O")
			}
			return
		}
	}
	t.Fatal("Hard did not drop the I")
}

func TestComputerAtMaximumGravity(t *testing.T) {
	g := benchmarkGame(4)
	g.lines = (maxMarathonLevel - 1) * linesPerLevel
	var bot computer
	queue := g.next
	for tick := range updateHz {
		dt := tickDuration(tick)
		c := bot.read(&g, dt, medium)
		e := g.update(c, dt)
		if e.rotated {
			return
		}
		if g.next != queue {
			t.Fatal("gravity locked the I before the computer could turn it")
		}
	}
	t.Fatal("computer did not attempt the vertical placement")
}

func TestVersusFixedInput(t *testing.T) {
	app, frame := testArcade(t, pvpMode)
	l := &app.versus
	keys := func(keys ...graphics.Key) { frame(graphicstest.Sample{Keys: keys}) }
	keys()
	keys(graphics.KeyEnter)
	a, b := &l.m.players[0], &l.m.players[1]
	if a.ready || *a != *b || len(l.sounds) != 1 || <-l.sounds != startSound {
		t.Fatal("expected synchronized start with one sound")
	}
	start := a.active
	keys(graphics.KeyA, graphics.KeyRight)
	if a.active != start.shifted(-1, 0) || b.active != start.shifted(1, 0) {
		t.Fatal("arrows and WASD must control different boards")
	}
	keys(graphics.KeySpace, graphics.KeyL)
	if a.board == [rows]row{} || a.held != empty || b.held != start.kind || b.board != [rows]row{} {
		t.Fatal("drop and hold leaked across boards")
	}
	frame(graphicstest.Sample{Connected: true})
	if l.renderer.padPlayer != 2 {
		t.Fatal("the controller should be shown on the P2 board")
	}
	start = b.active
	frame(graphicstest.Sample{Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonDPadLeft}})
	if b.active != start.shifted(-1, 0) {
		t.Fatal("controller should move player two")
	}
	keys()
	if l.renderer.padPlayer != 0 {
		t.Fatal("disconnecting should restore the keyboard pause prompts")
	}
	if !a.paused || !b.paused {
		t.Fatal("controller loss should pause both boards")
	}
	keys(graphics.KeyR)
	keys(graphics.KeyDown)
	keys(graphics.KeyEnter)
	keys(graphics.KeyTab)
	keys(graphics.KeyEnter)
	if l.m.cpu != medium || a.ready || b.ready || a.active.kind == b.active.kind {
		t.Fatal("Tab on the ready screen should select the computer")
	}
	frame(graphicstest.Sample{Connected: true})
	if l.renderer.padPlayer != 1 {
		t.Fatal("the controller should be shown on the human board")
	}
	start = a.active
	frame(graphicstest.Sample{Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonDPadLeft},
		Keys: []graphics.Key{graphics.KeyTab, graphics.KeyK}})
	if l.m.cpu != medium || a.active != start.shifted(-1, 0) || b.board != [rows]row{} {
		t.Fatal("computer match should route the controller to P1 and ignore P2 keys and Tab")
	}
	frame(graphicstest.Sample{Unfocused: true})
	keys()
	if !a.paused || !b.paused {
		t.Fatal("returning to focus should pause the match")
	}
	press := menuPress(frame, false)
	press(graphics.KeyDown, graphics.ButtonDPadDown)
	press(graphics.KeyDown, graphics.ButtonDPadDown)
	press(graphics.KeyEnter, graphics.ButtonSouth)
	frozen, bot := l.m, l.bot
	for range 2 * updateHz {
		keys()
	}
	if !a.dialog.showingHelp() || !b.dialog.showingHelp() || l.m != frozen || l.bot != bot {
		t.Fatal("Help should freeze both players and the computer's plan")
	}
	press(graphics.KeyBackspace, graphics.ButtonEast)
	press(graphics.KeyP, graphics.ButtonStart)
	for range resumeTicks {
		keys()
	}
	for range 3 * updateHz {
		keys()
	}
	if b.board == [rows]row{} || a.board != [rows]row{} {
		t.Fatal("computer should play autonomously on the right")
	}
}

func TestPvPDisconnectAfterKeyboardResume(t *testing.T) {
	for _, tc := range []struct {
		resume           graphics.Key
		switchToKeyboard bool
	}{
		{graphics.KeyEnter, false},
		{graphics.KeyP, false},
		{graphics.KeyBackspace, false},
		{graphics.KeyEnter, true},
	} {
		app, frame := testArcade(t, pvpMode)
		idle := graphicstest.Sample{Connected: true}
		key := func(k graphics.Key) {
			frame(idle)
			frame(graphicstest.Sample{Connected: true, Keys: []graphics.Key{k}})
		}
		key(graphics.KeyEnter)
		frame(graphicstest.Sample{Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonDPadLeft}})
		key(graphics.KeyP)
		key(tc.resume)
		for range resumeTicks {
			frame(idle)
		}
		if app.currentGame().paused || app.resumeLeft != 0 {
			t.Fatal("expected play to resume before disconnect")
		}
		if tc.switchToKeyboard {
			key(graphics.KeyRight)
		}
		frame(graphicstest.Sample{})
		for i, g := range app.versus.m.players {
			if g.paused == tc.switchToKeyboard {
				t.Errorf("board %d after resume with %v and disconnect: paused=%t, P2 switched to keyboard=%t", i+1, tc.resume, g.paused, tc.switchToKeyboard)
			}
		}
	}
}

func TestVersusRetainedViews(t *testing.T) {
	r := newVersusRenderer(newSpriteCanvas(versusWidth, versusHeight))
	a, b := make([]byte, versusWidth*versusHeight*4), make([]byte, versusWidth*versusHeight*4)
	m := newMatch(noCPU)
	check := func() {
		t.Helper()
		r.draw(&m)
		full := newVersusRenderer(newSpriteCanvas(versusWidth, versusHeight))
		full.draw(&m)
		r.screen.ReadPixels(a)
		full.screen.ReadPixels(b)
		if !bytes.Equal(a, b) {
			t.Fatal("retained match differs from fresh rendering")
		}
	}
	check()
	m = newMatch(medium)
	check()
	m.update([2]controls{{start: true}}, 0)
	check()
	m.players[0] = benchmarkGame(4)
	m.update([2]controls{{rotate: clockwise, drop: true}, {hold: true}}, frameStep)
	check()
	m.players[1].board[hiddenRows+4][0] = garbage
	m.update([2]controls{}, 140*time.Millisecond)
	check()
	m.players[1].board[hiddenRows+4][0] = empty
	m.update([2]controls{}, clearDuration)
	m.update([2]controls{{}, {drop: true}}, frameStep)
	check()
	for _, c := range []controls{{pause: true}, {menu: menuDown}, {menu: menuDown}, {menu: menuAccept}, {mute: true}, {menu: menuBack}, {pause: true}} {
		m.update([2]controls{c}, frameStep)
		check()
	}
	m.players[0].over = true
	check()
	// A single draw can cover a reset and the next start.
	m.update([2]controls{{restart: true}}, 0)
	m.update([2]controls{{start: true}}, 0)
	check()
}

func TestVersusIndependentRedraw(t *testing.T) {
	r := newVersusRenderer(newSpriteCanvas(versusWidth, versusHeight))
	m := match{players: [2]game{benchmarkGame(0), benchmarkGame(0)}}
	r.draw(&m)
	// Mark a tile the other player would repaint on a full redraw.
	r.sides[1].field.Pixel(0, 0, gold)
	if allocs := testing.AllocsPerRun(100, func() {
		for _, dx := range [...]int{1, -1} {
			m.update([2]controls{{dx: dx}}, 0)
			r.draw(&m)
		}
	}); allocs != 0 {
		t.Fatalf("moving one piece allocated %g objects", allocs)
	}
	if r.sides[1].field.GetPixel(0, 0) != gold {
		t.Fatal("moving on the left repainted the right field")
	}
}
