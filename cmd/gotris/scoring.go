package main

const (
	softDropPoints        = 1
	hardDropPoints        = 2
	comboStep             = 50
	backToBackPerfectQuad = 3200
)

type spinType int

const (
	noSpin spinType = iota
	miniSpin
	fullSpin
)

// The first two corners in facing order flank the T's protruding block.
func (g *game) tSpin() spinType {
	p := g.active
	if p.kind != shapeT || g.lastKick == 0 {
		return noSpin
	}
	corners := [...]point{{0, 0}, {2, 0}, {2, 2}, {0, 2}}
	occupied, front := 0, 0
	for i := range corners {
		c := corners[(p.facing+i)%4]
		x, y := p.origin.x+c.x, p.origin.y+c.y
		if x < 0 || x >= cols || y < 0 || y >= rows || g.board[y][x] != 0 {
			occupied++
			if i < 2 {
				front++
			}
		}
	}
	if occupied < 3 {
		return noSpin
	}
	if front == 2 || g.lastKick == 5 {
		return fullSpin
	}
	return miniSpin
}

type award struct {
	lines, points int
	spin          spinType
	perfect       bool
}

// https://tetris.wiki/Scoring#Recent_guideline_compatible_games
// Score the lock at the level before the clear. Drop points are paid as
// the piece moves and never receive a multiplier.
func (g *game) scoreLock(lines int, spin spinType, perfect bool) {
	base := [...][5]int{
		noSpin:   {0, 100, 300, 500, 800},
		miniSpin: {100, 200, 400},
		fullSpin: {400, 800, 1200, 1600},
	}[spin][lines]

	if lines == 0 {
		g.clearStreak = 0
	} else {
		difficult := lines == 4 || spin != noSpin
		bonus := difficult && g.backToBack
		if bonus {
			base = base * 3 / 2
		}
		g.backToBack = difficult
		if perfect {
			if lines == 4 && bonus {
				base += backToBackPerfectQuad
			} else {
				base += [...]int{0, 800, 1200, 1800, 2000}[lines]
			}
		}
		base += comboStep * g.clearStreak
		g.clearStreak++
	}
	points := base * g.marathonLevel()
	g.score += points
	g.lines += lines
	g.lastAward = award{lines: lines, points: points, spin: spin, perfect: perfect}
}
