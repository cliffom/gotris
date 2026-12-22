package main

import "time"

type difficulty int

const (
	noCPU difficulty = iota
	easy
	medium
	hard
)

var cpuLevels = [...]struct {
	name        string
	think, step time.Duration
}{
	easy:   {"EASY", 1150 * time.Millisecond, 300 * time.Millisecond},
	medium: {"MEDIUM", 650 * time.Millisecond, 180 * time.Millisecond},
	hard:   {"HARD", 350 * time.Millisecond, 100 * time.Millisecond},
}

// Plan on a copy, then play one ordinary input at a time. Gravity, kicks,
// lock delay and incoming garbage still go through game.update.
type computer struct {
	queue nextQueue
	wait  time.Duration
	plan  placementPlan
}

type placementPlan struct {
	turns, dx int
	value     int
}

// Outside the range of all board scores, even with two drops evaluated.
const topOutValue = -1 << 20

func (bot *computer) read(g *game, dt time.Duration, level difficulty) controls {
	if level == noCPU || g.ready || g.help || g.paused || g.over || g.clearLeft > 0 {
		return controls{}
	}
	// A new queue also catches a gravity lock before the plan finished.
	if bot.queue != g.next {
		bot.queue = g.next
		bot.wait = cpuLevels[level].think
		bot.plan = bestPlacement(*g, level)
		if level != easy && !g.holdUsed {
			swap := *g
			swap.hold()
			if !swap.over && bestPlacement(swap, level).value > bot.plan.value+12 {
				bot.queue = nextQueue{} // Replan even if Hold didn't advance the queue.
				return controls{hold: true}
			}
		}
	}
	// At high gravity a piece can land almost immediately. Leave time
	// to adjust it before the normal lock deadline.
	if g.placement.touched {
		bot.wait = min(bot.wait, lockDelay/2)
	}
	bot.wait -= dt
	if bot.wait > 0 {
		return controls{}
	}
	bot.wait = cpuLevels[level].step
	if bot.plan.turns != 0 {
		turn := min(1, bot.plan.turns)
		bot.plan.turns -= turn
		return controls{rotate: rotation(turn)}
	}
	if bot.plan.dx != 0 {
		step := max(-1, min(1, bot.plan.dx))
		bot.plan.dx -= step
		return controls{dx: step}
	}
	return controls{drop: true}
}

// Try reachable straight drops from each orientation, preferring the
// shorter turn and the current column when placements tie.
func bestPlacement(g game, level difficulty) placementPlan {
	best := placementPlan{value: -1 << 30}
	turnOptions := []int{0, 1, -1, 2}
	if g.active.kind == shapeO {
		turnOptions = turnOptions[:1]
	} else if level == easy {
		turnOptions = turnOptions[:2]
	}
	consider := func(trial game, turns, dx int) {
		if value := placementValue(trial, level); value > best.value {
			best = placementPlan{turns: turns, dx: dx, value: value}
		}
	}
orientations:
	for _, turns := range turnOptions {
		turned := g
		for range max(turns, -turns) {
			if !turned.rotate(rotation(min(1, turns))) {
				continue orientations
			}
		}
		consider(turned, turns, 0)
		for _, step := range [...]int{-1, 1} {
			trial := turned
			for dx := step; trial.move(step, 0); dx += step {
				consider(trial, turns, dx)
			}
		}
	}
	return best
}

func placementValue(g game, level difficulty) int {
	// Evaluate the stack before any unknown garbage hole is chosen.
	g.incoming = 0
	g.hardDrop()
	if g.clearLeft > 0 {
		g.clearRows()
		g.clearLeft = 0
		g.spawn()
	}
	if g.over {
		return topOutValue
	}
	var heights [cols]int
	holes, total := 0, 0
	for y, r := range g.board {
		for x, kind := range r {
			if kind != empty && heights[x] == 0 {
				heights[x] = rows - y
				total += heights[x]
			} else if kind == empty && heights[x] != 0 {
				holes++
			}
		}
	}
	roughness := 0
	for i := 1; i < cols; i++ {
		d := heights[i] - heights[i-1]
		roughness += max(d, -d)
	}
	// A covered hole costs more than an uneven surface. Favor clears
	// that can also send rows across to the other side.
	value := g.lastAward.lines*g.lastAward.lines*8 - 35*holes - 3*roughness - total
	if level == hard {
		// With room to build, save singles for a multi-row attack.
		if g.lastAward.lines == 1 && total < 6*cols {
			value -= 40
		}
		// A losing preview is still better than losing now. Hold will
		// be available again when that piece enters.
		value += max(bestPlacement(g, medium).value, topOutValue/2)
	}
	return value
}
