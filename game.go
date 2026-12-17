package main

import (
	"math"
	"math/rand/v2"
	"slices"
	"time"
)

const (
	cols          = 10
	visibleRows   = 20
	hiddenRows    = 20
	rows          = hiddenRows + visibleRows
	spawnY        = hiddenRows - 2
	clearDuration = 320 * time.Millisecond
	lockDelay     = 500 * time.Millisecond
	moveLimit     = 15
)

type point struct{ x, y int }

type piece struct {
	origin point
	blocks [4]point
	color  int // One-based index into the shape and color tables.
	size   int // Side length of the rotation square.
	facing int // SRS states 0, R, 2, L in clockwise order.
}

var pieces = [...]piece{
	{blocks: [4]point{{1, 0}, {0, 1}, {1, 1}, {2, 1}}, color: 1, size: 3},
	{blocks: [4]point{{1, 1}, {0, 1}, {1, 0}, {2, 0}}, color: 2, size: 3},
	{blocks: [4]point{{0, 0}, {1, 0}, {0, 1}, {1, 1}}, color: 3, size: 2},
	{blocks: [4]point{{0, 1}, {0, 0}, {1, 1}, {2, 1}}, color: 4, size: 3},
	{blocks: [4]point{{1, 1}, {0, 1}, {2, 1}, {3, 1}}, color: 5, size: 4},
	{blocks: [4]point{{1, 0}, {0, 0}, {1, 1}, {2, 1}}, color: 6, size: 3},
	{blocks: [4]point{{2, 1}, {0, 1}, {1, 1}, {2, 0}}, color: 7, size: 3},
}

type pieceBag struct {
	order     [len(pieces)]int
	remaining int
}

func (b *pieceBag) draw() piece {
	if b.remaining == 0 {
		copy(b.order[:], rand.Perm(len(pieces)))
		b.remaining = len(pieces)
	}
	b.remaining--
	return pieces[b.order[b.remaining]]
}

func (p piece) shifted(dx, dy int) piece {
	p.origin.x += dx
	p.origin.y += dy
	return p
}

func (p piece) position(i int) point {
	b := p.blocks[i]
	return point{p.origin.x + b.x, p.origin.y + b.y}
}

type row [cols]int // Color indices, with zero for an empty cell.

func (r row) full() bool {
	return !slices.Contains(r[:], 0)
}

type game struct {
	board               [rows]row
	bag                 pieceBag
	active, next, held  piece
	holdUsed            bool
	score, lines        int
	lastKick            int // 1–5 for a successful SRS turn, zero after translation.
	clearStreak         int
	backToBack          bool
	lastAward           award
	ready, paused, over bool
	fall                time.Duration
	placement           placement
	clearLeft           time.Duration
}

type placement struct {
	elapsed        time.Duration
	moves, lowestY int
	touched        bool
}

func newGame() game {
	g := game{ready: true}
	g.next = g.bag.draw()
	return g
}

func (g *game) level() int {
	return min(1+g.lines/10, 15)
}

func (g *game) fallInterval() time.Duration {
	// Fixed-goal Marathon gravity, in seconds per row.
	n := float64(g.level() - 1)
	return time.Duration(math.Round(math.Pow(0.8-0.007*n, n) * float64(time.Second)))
}

func (g *game) fits(p piece) bool {
	for i := range p.blocks {
		b := p.position(i)
		if b.x < 0 || b.x >= cols || b.y < 0 || b.y >= rows || g.board[b.y][b.x] != 0 {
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
		g.board[b.y][b.x] = g.active.color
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
	g.spawn()
}

func (g *game) spawn() {
	g.enter(g.next)
	g.next = g.bag.draw()
	g.holdUsed = false
}

func (g *game) enter(p piece) {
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
	g.held = pieces[g.active.color-1]
	if incoming.color == 0 {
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
	dx                                      int
	rotate                                  rotation
	start, down, drop, hold, pause, restart bool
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

func (g *game) advanceLock(dt time.Duration) {
	g.placement.elapsed += dt
	if g.placement.elapsed >= lockDelay {
		g.lock()
	}
}

func (g *game) update(c controls, dt time.Duration) {
	if c.restart {
		*g = newGame()
		return
	}
	if g.ready {
		if c.start {
			g.ready = false
			g.spawn()
		}
		return
	}
	if g.over {
		return
	}
	if c.pause {
		g.paused = !g.paused
		return
	}
	if g.paused {
		return
	}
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
		return
	}
	// Process each action separately: move 15 must lock before a second
	// input in the same frame can change the placement.
	if g.checkPlacement(false) {
		return
	}
	lockTime := dt
	if c.dx != 0 && g.move(c.dx, 0) {
		if g.checkPlacement(true) {
			return
		}
		lockTime = 0
	}
	if c.rotate != 0 && g.rotate(c.rotate) {
		if g.checkPlacement(true) {
			return
		}
		lockTime = 0
	}
	if c.drop {
		landing := g.landing()
		if distance := landing.origin.y - g.active.origin.y; distance > 0 {
			g.score += 2 * distance
			g.lastKick = 0
			g.active = landing
		}
		g.lock()
		return
	}
	if g.grounded() {
		g.advanceLock(lockTime)
		return
	}
	interval := g.fallInterval()
	g.fall += dt
	if c.down {
		// One manual step, even if gravity is also due this frame.
		g.fall = max(g.fall, interval)
		g.score++
	}
	// Faster levels can cross several rows in one frame.
	for g.fall >= interval {
		g.fall -= interval
		g.move(0, 1)
		// Only the part of the frame after touchdown counts toward locking.
		remaining := g.fall
		if g.checkPlacement(false) {
			return
		}
		if g.grounded() {
			g.advanceLock(remaining)
			return
		}
	}
}
