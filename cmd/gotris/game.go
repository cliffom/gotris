package main

import (
	"math"
	"slices"
	"time"
)

const (
	cols             = 10
	visibleRows      = 20
	hiddenRows       = 20
	rows             = hiddenRows + visibleRows
	spawnY           = hiddenRows - 2
	clearDuration    = 320 * time.Millisecond
	cheerDuration    = 900 * time.Millisecond
	lockDelay        = 500 * time.Millisecond
	moveLimit        = 15
	linesPerLevel    = 10
	maxMarathonLevel = 15
	previewCount     = 6
)

type row [cols]shape
type nextQueue [previewCount]shape

func (r row) full() bool {
	return !slices.Contains(r[:], empty)
}

type game struct {
	board               [rows]row
	bag                 pieceBag
	active              piece
	next                nextQueue
	held                shape
	holdUsed            bool
	score, lines        int
	incoming            int // Garbage waiting for a lock without a clear.
	lastKick            int // 1–5 for a successful SRS turn, zero after translation.
	clearStreak         int
	backToBack          bool
	lastAward           award
	ready, paused, over bool
	help, muted         bool
	dialog              dialog
	sceneOffset         int
	fall                time.Duration
	placement           placement
	clearLeft           time.Duration
	elapsed, cheerUntil time.Duration
}

type placement struct {
	elapsed        time.Duration
	moves, lowestY int
	touched        bool
}

func newGame() game {
	g := game{ready: true, bag: newBag()}
	for i := range g.next {
		g.next[i] = g.bag.draw()
	}
	return g
}

func (g *game) level() int {
	return 1 + g.lines/linesPerLevel
}

// The level counter and scenery keep advancing after speed and scoring cap.
func (g *game) marathonLevel() int {
	return min(g.level(), maxMarathonLevel)
}

func (g *game) fallInterval() time.Duration {
	// Fixed-goal Marathon gravity, in seconds per row.
	n := float64(g.marathonLevel() - 1)
	return time.Duration(math.Round(math.Pow(0.8-0.007*n, n) * float64(time.Second)))
}

func (g *game) fits(p piece) bool {
	for i := range p.blocks {
		b := p.position(i)
		if b.x < 0 || b.x >= cols || b.y < 0 || b.y >= rows || g.board[b.y][b.x] != empty {
			return false
		}
	}
	return true
}

func (g *game) move(dx, dy int) bool {
	p := g.active.shifted(dx, dy)
	if !g.fits(p) {
		return false
	}
	g.active = p
	g.lastKick = 0
	return true
}

func (g *game) landing() piece {
	p := g.active
	for g.fits(p.shifted(0, 1)) {
		p.origin.y++
	}
	return p
}

func (g *game) lock() {
	visible := false
	for i := range g.active.blocks {
		b := g.active.position(i)
		g.board[b.y][b.x] = g.active.kind
		visible = visible || b.y >= hiddenRows
	}
	if !visible {
		g.over = true
		return
	}
	// Leave completed rows on the board until their animation finishes.
	for _, r := range g.board {
		if r.full() {
			g.clearLeft = clearDuration
			return
		}
	}
	g.scoreLock(0, g.tSpin(), false)
	if g.incoming > 0 {
		g.raiseGarbage()
		if g.over {
			return
		}
	}
	g.spawn()
}

func (g *game) start() {
	g.ready = false
	g.spawn()
}

func (g *game) spawn() {
	g.enter(g.next[0])
	copy(g.next[:], g.next[1:])
	g.next[len(g.next)-1] = g.bag.draw()
	g.holdUsed = false
}

func (g *game) enter(kind shape) {
	p := kind.piece()
	// Check the spawn cells above the skyline before the free entry step.
	g.active = p.shifted((cols-p.size)/2, spawnY)
	g.lastKick = 0
	g.over = !g.fits(g.active)
	if !g.over {
		g.move(0, 1)
	}
	g.fall = 0
	g.placement = placement{lowestY: g.active.origin.y}
}

func (g *game) hold() {
	// Store the original orientation, regardless of how the piece was rotated.
	incoming := g.held
	g.held = g.active.kind
	if incoming == empty {
		g.spawn()
	} else {
		g.enter(incoming)
	}
	g.holdUsed = true
}

func (g *game) clearRows() {
	spin := g.tSpin() // Read the corners before removing any rows.
	write := rows - 1
	for y := rows - 1; y >= 0; y-- {
		if !g.board[y].full() {
			g.board[write] = g.board[y]
			write--
		}
	}
	n := write + 1
	clear(g.board[:n])
	g.scoreLock(n, spin, g.board == [rows]row{})
}

type controls struct {
	menu                        menuCommand
	dx                          int
	rotate                      rotation
	down, drop, hold            bool
	start, pause, restart, help bool
	interrupted                 bool
	cycleSky, mute              bool
}

func (g *game) grounded() bool {
	return !g.fits(g.active.shifted(0, 1))
}

// checkPlacement reports whether the move limit locked the piece. Keep
// counting after a kick until the rotation center reaches a new low.
func (g *game) checkPlacement(adjusted bool) bool {
	p := &g.placement
	if y := g.active.origin.y; y > p.lowestY {
		*p = placement{lowestY: y}
	}
	if adjusted && p.touched {
		p.elapsed = 0
		p.moves = min(moveLimit, p.moves+1)
	}
	if !g.grounded() {
		return false
	}
	p.touched = true
	g.fall = 0
	if p.moves == moveLimit {
		g.lock()
		return true
	}
	return false
}

// Report the lock on the tick it happens, after any last adjustments.
func (g *game) advanceLock(dt time.Duration) bool {
	g.placement.elapsed += dt
	if g.placement.elapsed < lockDelay {
		return false
	}
	g.lock()
	return true
}

// Report actions that actually happened, including turns that lock a piece
// or leave a square in place. These events last for just one update.
type gameEvents struct {
	started, paused, resumed   bool
	gameOver, restarted        bool
	rotated, hardDropped, held bool
	settled                    bool // Locked by the timer or move limit.
	clearing                   int
}

func (g *game) update(c controls, dt time.Duration) (events gameEvents) {
	// Either a lock or a blocked entry (including Hold) can end the game.
	wasOver := g.over
	defer func() { events.gameOver = !wasOver && g.over }()

	if c.menu != 0 {
		c = g.resolveMenu(c, g.over)
	}
	if c.cycleSky {
		g.sceneOffset = (g.sceneOffset + 1) % len(landscapes)
	}
	if c.mute {
		g.muted = !g.muted
	}
	if c.help {
		g.help = !g.help
		return
	}
	if g.help {
		return
	}
	if c.restart {
		muted := g.muted
		*g = newGame()
		g.muted = muted
		events.restarted = true
	}
	if g.ready {
		if c.start {
			g.start()
			events.started = true
		}
		return
	}
	if g.over {
		return
	}
	// The first callback after regaining focus must never resume play.
	if c.interrupted {
		c.pause = !g.paused
	}
	if c.pause {
		g.paused = !g.paused
		if !g.paused {
			g.dialog = dialog{}
		}
		events.paused = g.paused
		events.resumed = !g.paused
		return
	}
	if g.paused {
		return
	}
	g.elapsed += dt
	if g.clearLeft > 0 {
		g.clearLeft = max(0, g.clearLeft-dt)
		if g.clearLeft == 0 {
			g.clearRows()
			g.spawn()
		}
		return
	}
	if c.hold && !g.holdUsed {
		g.hold()
		events.held = true
		return
	}

	events = g.updatePiece(c, dt)
	// Signal a clear on the first flash. Scoring and collapse still wait
	// for the animation, and subsequent updates take the clearLeft path.
	if g.clearLeft > 0 {
		g.cheerUntil = g.elapsed + cheerDuration
		for _, r := range g.board {
			if r.full() {
				events.clearing++
			}
		}
	}
	return events
}

func (g *game) updatePiece(c controls, dt time.Duration) (events gameEvents) {
	// Process each action separately: move 15 must lock before a second
	// input in the same frame can change the placement.
	if g.checkPlacement(false) {
		events.settled = true
		return
	}
	lockTime := dt
	if c.dx != 0 && g.move(c.dx, 0) {
		if g.checkPlacement(true) {
			events.settled = true
			return
		}
		lockTime = 0
	}
	if c.rotate != 0 && g.rotate(c.rotate) {
		events.rotated = true
		if g.checkPlacement(true) {
			events.settled = true
			return
		}
		lockTime = 0
	}
	switch {
	case c.drop:
		g.hardDrop()
		events.hardDropped = true
	case g.grounded():
		events.settled = g.advanceLock(lockTime)
	default:
		events.settled = g.advanceFall(dt, c.down)
	}
	return events
}

func (g *game) hardDrop() {
	landing := g.landing()
	if distance := landing.origin.y - g.active.origin.y; distance > 0 {
		g.score += hardDropPoints * distance
		g.lastKick = 0
		g.active = landing
	}
	g.lock()
}

// advanceFall handles gravity and soft drops and reports a lock if the
// remaining time after touchdown is enough to finish the lock delay.
func (g *game) advanceFall(dt time.Duration, softDrop bool) bool {
	interval := g.fallInterval()
	g.fall += dt
	if softDrop {
		// One manual step, even if gravity is also due this frame.
		g.fall = max(g.fall, interval)
		g.score += softDropPoints
	}
	// Faster levels can cross several rows in one frame.
	for g.fall >= interval {
		g.fall -= interval
		g.move(0, 1)
		// Only the part of the frame after touchdown counts toward locking.
		remaining := g.fall
		if g.checkPlacement(false) {
			return true
		}
		if g.grounded() {
			return g.advanceLock(remaining)
		}
	}
	return false
}
