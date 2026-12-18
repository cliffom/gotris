package main

type rotation int

const (
	clockwise        rotation = 1
	counterclockwise rotation = -1
)

// SRS clockwise tests in order, with positive Y pointing up.
// https://www.tetris.wiki/Super_Rotation_System#Wall_Kicks
var jlstzKicks = [4][5]point{
	{{0, 0}, {-1, 0}, {-1, 1}, {0, -2}, {-1, -2}}, // 0 -> R
	{{0, 0}, {1, 0}, {1, -1}, {0, 2}, {1, 2}},     // R -> 2
	{{0, 0}, {1, 0}, {1, 1}, {0, -2}, {1, -2}},    // 2 -> L
	{{0, 0}, {-1, 0}, {-1, -1}, {0, 2}, {-1, 2}},  // L -> 0
}

var iKicks = [4][5]point{
	{{0, 0}, {-2, 0}, {1, 0}, {-2, -1}, {1, 2}}, // 0 -> R
	{{0, 0}, {-1, 0}, {2, 0}, {-1, 2}, {2, -1}}, // R -> 2
	{{0, 0}, {2, 0}, {-1, 0}, {2, 1}, {-1, -2}}, // 2 -> L
	{{0, 0}, {1, 0}, {-2, 0}, {1, -2}, {-2, 1}}, // L -> 0
}

func (g *game) rotate(direction rotation) bool {
	p := g.active
	if direction == 0 {
		return false
	}
	if p.kind == shapeO {
		// O rotates in place. It still counts for lock delay.
		return true
	}

	// Rotate around the center of the 3x3 square (4x4 for I).
	from := p.facing
	p.facing = (from + int(direction) + 4) % 4
	for i, b := range p.blocks {
		if direction == clockwise {
			p.blocks[i] = point{p.size - 1 - b.y, b.x}
		} else {
			p.blocks[i] = point{b.y, p.size - 1 - b.x}
		}
	}

	table := &jlstzKicks
	if p.kind == shapeI {
		table = &iKicks
	}
	// Reverse turns negate the corresponding clockwise offsets in the
	// same test order. Board Y increases downward.
	if direction == counterclockwise {
		from = p.facing
	}
	for i, kick := range table[from] {
		q := p.shifted(int(direction)*kick.x, -int(direction)*kick.y)
		if g.fits(q) {
			g.active = q
			g.lastKick = i + 1
			return true
		}
	}
	return false
}
