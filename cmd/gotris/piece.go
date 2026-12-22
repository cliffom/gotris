package main

import "math/rand/v2"

// A shape identifies a piece independently of its orientation and palette.
// The zero value represents an empty board cell or an unused hold slot.
type shape uint8

const (
	empty shape = iota
	shapeT
	shapeS
	shapeO
	shapeJ
	shapeI
	shapeZ
	shapeL
	garbage // Board cells only. Never dealt by the bag.
)

var allShapes = [...]shape{shapeT, shapeS, shapeO, shapeJ, shapeI, shapeZ, shapeL}

type point struct{ x, y int }

var layouts = [...]struct {
	blocks [4]point
	size   int
}{
	shapeT: {blocks: [4]point{{1, 0}, {0, 1}, {1, 1}, {2, 1}}, size: 3},
	shapeS: {blocks: [4]point{{1, 1}, {0, 1}, {1, 0}, {2, 0}}, size: 3},
	shapeO: {blocks: [4]point{{0, 0}, {1, 0}, {0, 1}, {1, 1}}, size: 2},
	shapeJ: {blocks: [4]point{{0, 1}, {0, 0}, {1, 1}, {2, 1}}, size: 3},
	shapeI: {blocks: [4]point{{1, 1}, {0, 1}, {2, 1}, {3, 1}}, size: 4},
	shapeZ: {blocks: [4]point{{1, 0}, {0, 0}, {1, 1}, {2, 1}}, size: 3},
	shapeL: {blocks: [4]point{{2, 1}, {0, 1}, {1, 1}, {2, 0}}, size: 3},
}

type piece struct {
	origin point
	blocks [4]point
	kind   shape
	size   int // Side length of the rotation square.
	facing int // SRS states 0, R, 2, L in clockwise order.
}

// piece returns a fresh piece in its spawn orientation.
func (s shape) piece() piece {
	layout := layouts[s]
	return piece{kind: s, blocks: layout.blocks, size: layout.size}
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

type pieceBag struct {
	order     [len(allShapes)]shape
	remaining int
	// Local PvP copies the generator so players can draw at different
	// speeds from the same sequence. The CPU has its own seed.
	rng rand.PCG
}

func newBag() pieceBag {
	return pieceBag{rng: *rand.NewPCG(rand.Uint64(), rand.Uint64())}
}

func (b *pieceBag) draw() shape {
	if b.remaining == 0 {
		b.order = allShapes
		rand.New(&b.rng).Shuffle(len(b.order), func(i, j int) {
			b.order[i], b.order[j] = b.order[j], b.order[i]
		})
		b.remaining = len(b.order)
	}
	b.remaining--
	return b.order[b.remaining]
}
