package main

import (
	"bytes"
	"testing"
)

func TestMuteToggle(t *testing.T) {
	g := newGame()
	if g.muted {
		t.Fatal("expected sound on at launch")
	}
	for _, input := range []controls{{}, {start: true}, {pause: true}, {menu: menuDown}, {menu: menuDown}, {menu: menuAccept}, {menu: menuBack}, {pause: true}} {
		g.update(input, frameStep)
		before := g
		g.update(controls{mute: true}, 0)
		if !g.muted {
			t.Fatalf("mute ignored after %+v", input)
		}
		g.update(controls{mute: true}, 0)
		if g != before {
			t.Fatalf("toggling mute changed gameplay after %+v", input)
		}
	}
	g.over = true
	g.update(controls{mute: true}, frameStep)
	g.update(controls{restart: true}, frameStep)
	if !g.ready || !g.muted {
		t.Fatal("muting at game over should carry over to the start screen")
	}
}

func TestStopSoundsDiscardsPendingEffects(t *testing.T) {
	q := make(soundQueue, 2)
	q.play(dropSound)
	q.play(quadSound)
	q.stop()
	if len(q) != 1 || <-q != stopSounds {
		t.Fatal("a full queue should be replaced by a single stop request")
	}
}

func TestStartPauseAndResumeSounds(t *testing.T) {
	g := newGame()
	q := make(soundQueue, 8)
	silent := func(c controls) {
		t.Helper()
		q.playEvents(g.update(c, frameStep))
		if len(q) != 0 {
			t.Fatalf("unexpected sound for %+v", c)
		}
	}
	cue := func(c controls, want sound) {
		t.Helper()
		q.playEvents(g.update(c, frameStep))
		if len(q) != 1 || <-q != want {
			t.Fatalf("expected sound %d once for %+v", want, c)
		}
	}
	silent(controls{pause: true})
	cue(controls{start: true}, startSound)
	silent(controls{start: true})
	cue(controls{pause: true}, pauseSound)
	silent(controls{})
	silent(controls{menu: menuDown})
	silent(controls{menu: menuDown})
	silent(controls{menu: menuAccept})
	silent(controls{menu: menuBack})
	cue(controls{pause: true}, resumeSound)
	silent(controls{})
	cue(controls{pause: true}, pauseSound)
	cue(controls{restart: true}, stopSounds)
	cue(controls{start: true}, startSound)
}

func TestHoldSound(t *testing.T) {
	g := newGame()
	g.update(controls{start: true}, frameStep)
	q := make(soundQueue, 8)
	hold := controls{hold: true}
	for _, action := range []string{"store", "swap"} {
		q.playEvents(g.update(hold, frameStep))
		if len(q) != 1 || <-q != holdSound {
			t.Fatalf("expected one hold sound on %s", action)
		}
		q.playEvents(g.update(hold, frameStep))
		if len(q) != 0 {
			t.Fatalf("ignored hold after %s made a sound", action)
		}
		g.update(controls{drop: true}, frameStep)
	}
}

func TestGameOverSound(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input controls
	}{
		{"blocked hold", controls{hold: true}},
		{"blocked spawn", controls{drop: true}},
		{"hidden lock", controls{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := benchmarkGame(0)
			g.held, g.next[0] = shapeO, shapeO
			if tc.input.hold || tc.input.drop {
				g.board[spawnY][4] = shapeT
			} else {
				g.board[hiddenRows][3] = shapeT
				g.enter(shapeT)
			}
			q := make(soundQueue, 8)
			q.playEvents(g.update(tc.input, lockDelay))
			if !g.over || len(q) != 1 || <-q != gameOverSound {
				t.Fatal("expected only the game-over fanfare on the losing update")
			}
			q.playEvents(g.update(controls{}, frameStep))
			q.playEvents(g.update(controls{drop: true}, frameStep))
			if len(q) != 0 {
				t.Fatal("game-over fanfare repeated")
			}
			q.playEvents(g.update(controls{restart: true}, frameStep))
			if len(q) != 1 || <-q != stopSounds {
				t.Fatal("reset did not stop the fanfare")
			}
		})
	}
}

func TestClearSounds(t *testing.T) {
	for i, want := range []sound{singleSound, doubleSound, tripleSound, quadSound} {
		g := benchmarkGame(i + 1)
		q := make(soundQueue, 8)
		q.playEvents(g.update(controls{rotate: clockwise, drop: true}, 0))
		if len(q) != 3 || <-q != turnSound || <-q != dropSound || <-q != want {
			t.Fatalf("%d rows: expected turn, impact and clear on the same update", i+1)
		}
		q.playEvents(g.update(controls{rotate: clockwise, drop: true}, clearDuration/2))
		if len(q) != 0 {
			t.Fatal("ignored inputs during the clear made a sound")
		}
		q.playEvents(g.update(controls{}, clearDuration/2))
		q.playEvents(g.update(controls{}, frameStep))
		if len(q) != 0 {
			t.Fatalf("%d rows: clear replayed when the animation ended", i+1)
		}
	}
}

func TestTimedLockClearSound(t *testing.T) {
	g := benchmarkGame(2)
	g.rotate(clockwise)
	g.active = g.landing()
	events := g.update(controls{}, lockDelay)
	if events != (gameEvents{settled: true, clearing: 2}) || g.clearLeft != clearDuration || g.lines != 0 {
		t.Fatalf("expected a lock and a double clear at the first flash, got %+v", events)
	}
	q := make(soundQueue, 8)
	q.playEvents(events)
	q.playEvents(g.update(controls{}, clearDuration))
	if len(q) != 2 || <-q != settleSound || <-q != doubleSound {
		t.Fatal("expected one landing and one clear sound")
	}
}

func TestActionSounds(t *testing.T) {
	q := make(soundQueue, 8)
	g := gameWithT()
	g.board[hiddenRows-1][3], g.board[hiddenRows-1][5] = 2, 2
	g.board[hiddenRows+2] = row{0, 2, 2, 2, 2, 2, 2, 2, 2, 1}
	q.playEvents(g.update(controls{rotate: counterclockwise}, 0))
	g.update(controls{pause: true}, 0)
	q.playEvents(g.update(controls{rotate: clockwise, drop: true}, frameStep))
	if len(q) != 0 {
		t.Fatal("a blocked turn or paused input made a sound")
	}

	// An O rotation can succeed without changing any visible pixels.
	g = benchmarkGame(0)
	g.enter(shapeO)
	_, events := g.frame(benchmarkRenderer(), controls{rotate: counterclockwise}, 0)
	q.playEvents(events)
	if len(q) != 1 || <-q != turnSound {
		t.Fatal("missing in-place rotation sound")
	}
}

func TestSettleSound(t *testing.T) {
	for _, soft := range []bool{false, true} {
		g := benchmarkGame(0)
		g.active = g.landing().shifted(0, -1)
		q := make(soundQueue, 8)
		c := controls{down: soft}
		dt := g.fallInterval()
		if soft {
			dt = frameStep
		}
		q.playEvents(g.update(c, dt))
		q.playEvents(g.update(c, lockDelay-frameStep))
		q.playEvents(g.update(controls{dx: 1}, frameStep))
		q.playEvents(g.update(c, lockDelay-frameStep))
		if !g.grounded() || len(q) != 0 {
			t.Fatalf("soft=%t: landing should stay silent while the piece can still move", soft)
		}
		q.playEvents(g.update(c, frameStep))
		q.playEvents(g.update(c, frameStep))
		if len(q) != 1 || <-q != settleSound {
			t.Fatalf("soft=%t: expected one quiet tap on lock", soft)
		}
	}
}

func TestSettleSoundOnMoveLimit(t *testing.T) {
	g := benchmarkGame(0)
	g.active = g.landing()
	q := make(soundQueue, 8)
	for i := range moveLimit {
		q.playEvents(g.update(controls{dx: 1 - 2*(i%2), drop: i == moveLimit-1}, 0))
	}
	if len(q) != 1 || <-q != settleSound {
		t.Fatal("move limit should lock before processing a simultaneous hard drop")
	}
}

func TestVersusSettleSound(t *testing.T) {
	for _, both := range []bool{false, true} {
		m := match{players: [2]game{benchmarkGame(0), benchmarkGame(0)}}
		m.players[1].active = m.players[1].landing()
		if both {
			m.players[0].active = m.players[0].landing()
		}
		q := make(soundQueue, 8)
		q.playEvents(m.update([2]controls{}, lockDelay))
		if len(q) != 1 || <-q != settleSound {
			t.Fatalf("both=%t: expected one landing sound for the tick", both)
		}
	}
}

func TestSoundClips(t *testing.T) {
	clips := soundClips()
	for id, pcm := range clips {
		if len(pcm) < 4 || len(pcm)%2 != 0 || len(bytes.Trim(pcm, "\x00")) == 0 {
			t.Fatalf("sound %d has missing or invalid 16-bit samples", id)
		}
		if pcm[0] != 0 || pcm[1] != 0 || pcm[len(pcm)-2] != 0 || pcm[len(pcm)-1] != 0 {
			t.Fatalf("sound %d must start and end at zero", id)
		}
		for other := range id {
			if bytes.Equal(pcm, clips[other]) {
				t.Fatalf("sounds %d and %d are identical", id, other)
			}
		}
	}
}
