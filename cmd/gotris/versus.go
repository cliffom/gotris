package main

import (
	"math/rand/v2"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
)

type match struct {
	players [2]game
	sent    [2]int
	cpu     difficulty
}

func newMatch(cpu difficulty) match {
	g := newGame()
	right := g
	if cpu != noCPU {
		// The CPU gets its own shuffled bags and a distinct opening piece.
		// Later draws can still coincide, just like two independent deals.
		for right.next[0] == g.next[0] {
			right = newGame()
		}
	}
	return match{players: [2]game{g, right}, cpu: cpu}
}

func (m *match) over() bool {
	return m.players[0].over || m.players[1].over
}

// Shared commands apply to the whole match. Both players finish the same
// tick before we decide the result or queue an attack for a future lock.
func (m *match) update(c [2]controls, dt time.Duration) gameEvents {
	a, b := &m.players[0], &m.players[1]
	// Pause and game over share one selection across both boards. Resolve
	// simultaneous keyboard and controller presses once per tick.
	c[0].pause = c[0].pause || c[1].pause
	c[0].interrupted = c[0].interrupted || c[1].interrupted
	c[0].help = c[0].help || c[1].help
	c[0].restart = c[0].restart || c[1].restart
	if c[0].menu != 0 || c[1].menu != 0 {
		// A controller cancel or repeated menu shortcut must not get
		// overridden by a simultaneous keyboard confirmation.
		if c[0].menu == 0 || c[1].menu == menuBack || c[1].menu == menuReturn {
			c[0].menu = c[1].menu
		}
		c[1].menu = 0
		c[0] = a.resolveMenu(c[0], m.over())
		b.dialog = a.dialog
	}
	if c[0].mute || c[1].mute {
		a.muted, b.muted = !a.muted, !a.muted
	}
	if c[0].help {
		a.help, b.help = !a.help, !a.help
		return gameEvents{}
	}
	if a.help {
		return gameEvents{}
	}
	if c[0].restart {
		muted := a.muted
		*m = newMatch(m.cpu)
		a.muted, b.muted = muted, muted
		if c[0].start {
			a.start()
			b.start()
		}
		return gameEvents{restarted: true, started: c[0].start}
	}
	if m.over() {
		return gameEvents{}
	}
	c[0].mute, c[1].mute = false, false
	c[0].start = c[0].start || c[1].start
	c[1].start, c[1].pause, c[1].interrupted = c[0].start, c[0].pause, c[0].interrupted
	left := a.update(c[0], dt)
	right := b.update(c[1], dt)
	if m.over() {
		return gameEvents{gameOver: true}
	}
	if left.clearing != 0 || right.clearing != 0 {
		m.exchange(left.clearing, right.clearing)
	}
	// One sound per action, even when both players act at once.
	left.rotated = left.rotated || right.rotated
	left.hardDropped = left.hardDropped || right.hardDropped
	left.settled = left.settled || right.settled
	left.held = left.held || right.held
	left.clearing = max(left.clearing, right.clearing)
	return left
}

func (m *match) exchange(left, right int) {
	attack := [...]int{0, 0, 1, 2, 4}
	out := [2]int{attack[left], attack[right]}
	// Defend against pending rows first, then cancel simultaneous attacks.
	for i := range out {
		g := &m.players[i]
		blocked := min(out[i], g.incoming)
		out[i] -= blocked
		g.incoming -= blocked
	}
	blocked := min(out[0], out[1])
	for i, n := range out {
		m.sent[i] += n - blocked
		m.players[1-i].incoming += n - blocked
	}
}

// Raise the stack before spawning, never under a moving piece or during
// a clear. Each delivery has one open column through all its rows.
func (g *game) raiseGarbage() {
	n := min(g.incoming, rows)
	g.incoming = 0
	for _, r := range g.board[:n] {
		if r != (row{}) {
			g.over = true
			return
		}
	}
	copy(g.board[:], g.board[n:])
	hole := rand.IntN(cols)
	var line row
	for x := range line {
		if x != hole {
			line[x] = garbage
		}
	}
	for y := rows - n; y < rows; y++ {
		g.board[y] = line
	}
}

type versusLoop struct {
	m        match
	renderer *versusRenderer
	input    [2]playerInput
	bot      computer
	display  controllerDisplay
	sounds   soundQueue
	tick     int
}

func (l *versusLoop) resetPlayers(usingPad bool) {
	l.bot, l.input = computer{}, [2]playerInput{}
	if l.m.cpu == noCPU {
		l.input[1].usingPad = usingPad
	} else {
		l.input[0].usingPad = usingPad
	}
}

func (l *versusLoop) update(in graphics.Input) bool {
	pad := in.Gamepad()
	l.display.update(pad.Connected())
	dt := tickDuration(l.tick)
	l.tick = (l.tick + 1) % updateHz
	// The single standard controller belongs to P2 in local play and
	// follows the human to P1 when the computer takes the right side.
	over := l.m.over()
	read := func(i int, pad padInput, mode gameMode) controls {
		return l.input[i].readKeys(&l.m.players[i], dt, in.KeyPressed, in.KeyDown, pad, versusKeys[i], mode, over)
	}
	var c [2]controls
	buttons := samplePad(pad)
	if l.m.cpu != noCPU {
		c[0] = read(0, buttons, cpuMode)
		if !over && !c[0].pause && !c[0].help && c[0].menu == 0 && !in.Interrupted() {
			c[1] = l.bot.read(&l.m.players[1], dt, l.m.cpu)
		}
	} else {
		c[0] = read(0, padInput{}, pvpMode)
		c[1] = read(1, buttons, pvpMode)
	}
	c[0].interrupted = in.Interrupted()
	wasMuted := l.m.players[0].muted
	events := l.m.update(c, dt)
	if events.restarted {
		l.resetPlayers(events.started && buttons.pressed&padA != 0)
	}
	if !l.m.players[0].muted {
		l.sounds.playEvents(events)
	} else if !wasMuted {
		l.sounds.stop()
	}
	return true
}

func (l *versusLoop) draw() {
	l.renderer.draw(&l.m)
}
