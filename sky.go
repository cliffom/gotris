package main

import (
	"math/rand/v2"

	"github.com/cliffom/turbo-go/graphics"
)

// Paint the scenery once. The canvas keeps these pixels between frames.
func landscape(s *graphics.Canvas) {
	rng := rand.New(rand.NewPCG(7, 13))
	for y := 0; y < height; y += 4 {
		t := min(1, float64(y)/520)
		s.FillRectangle(0, y, width-1, y+3, graphics.RGB(
			uint8(22+219*t*t), uint8(22+106*t*t), uint8(68+97*t)))
	}
	for range 170 {
		x, y := rng.IntN(width), rng.IntN(450)
		s.FillRectangle(x, y, x+1, y+1, lilac)
		if rng.IntN(6) == 0 {
			s.FillRectangle(x-3, y, x+4, y+1, ivory)
			s.FillRectangle(x, y-4, x+1, y+5, ivory)
		}
	}
	s.FillCircle(178, 463, 38, 0xffaa84)
	s.FillCircle(178, 463, 32, 0xffde98)
	for _, p := range []point{{-14, 474}, {118, 513}, {240, 452}, {680, 501}, {808, 486}, {920, 437}} {
		for i := 0; i < 68; i++ {
			y := p.y + 3*i
			x := p.x + 3*(rng.IntN(3)-1)
			s.FillRectangle(x-3*i, y, x, y+2, 0x66518d)
			s.FillRectangle(x+1, y, x+3*i, y+2, 0x493968)
			if i < 16 {
				s.FillRectangle(x-3*i, y, x-3*i+min(i, 16-i)*5, y+2, 0xffb099)
			}
		}
	}
	for layer, ink := range []graphics.Color{0x373165, 0x242047, 0x11112d} {
		for x := 0; x < width; x += 8 + layer*6 {
			y := 522 + layer*37 + rng.IntN(15)
			h := 20 + rng.IntN(25+layer*32)
			s.FillRectangle(x-12, y-12, x+12, height-1, ink)
			for i := 0; i < h; i += 4 {
				w := 2 + i/5 + (i%24)/3
				s.FillRectangle(x-w, y-h+i, x+w, y-h+i+4, ink)
			}
		}
	}
}
