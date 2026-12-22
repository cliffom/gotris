package main

import (
	"math"
	"math/rand/v2"

	graphics "github.com/cliffom/turbo-graphics"
)

type scenery int

const (
	sunset scenery = iota
	moonlight
	aurora
	sunrise
	glitch
)

var landscapes = [...]struct {
	ridge, shadow, snow graphics.Color
	pines               [3]graphics.Color
}{
	sunset:    {0x66518d, 0x493968, 0xffb099, [3]graphics.Color{0x373165, 0x242047, 0x11112d}},
	moonlight: {0x465298, 0x323775, 0xabceff, [3]graphics.Color{0x262c65, 0x161c47, 0x090e28}},
	aurora:    {0x38728b, 0x26466c, 0x99ffed, [3]graphics.Color{0x183f56, 0x102941, 0x091429}},
	sunrise:   {0x9c5878, 0x653d65, 0xffe1a1, [3]graphics.Color{0x56315c, 0x361f43, 0x1c1431}},
	glitch:    {0x783fa7, 0x3b1b70, 0x38ebff, [3]graphics.Color{0x49196a, 0x240f45, 0x0b071e}},
}

func (g *game) scenery() scenery {
	const levelsPerScene = 3
	return scenery(((g.level()-1)/levelsPerScene + g.sceneOffset) % len(landscapes))
}

func blend(a, b graphics.Color, t float64) graphics.Color {
	channel := func(x, y uint8) uint8 {
		return uint8(float64(x) + (float64(y)-float64(x))*t)
	}
	return graphics.RGB(
		channel(uint8(a>>16), uint8(b>>16)),
		channel(uint8(a>>8), uint8(b>>8)),
		channel(uint8(a), uint8(b)))
}

func (scene scenery) skyColor(t float64) graphics.Color {
	switch scene {
	case moonlight:
		return blend(0x090d33, 0x7073da, t*t)
	case aurora:
		return blend(0x0c1238, 0x358c99, t*t)
	case glitch:
		return blend(0x08061c, 0xe61480, t*t*t)
	case sunrise:
		if t < 0.7 {
			return blend(0x302d6b, 0xdc7898, t*t/0.49)
		}
		return blend(0xdc7898, 0xffce80, (t-0.7)/0.3)
	default:
		return graphics.RGB(uint8(22+219*t*t), uint8(22+106*t*t), uint8(68+97*t))
	}
}

func landscape(s *graphics.Canvas, scene scenery) {
	if s.Size().X == versusWidth {
		drawLandscape(s, scene, 270, []point{{-14, 474}, {118, 513}, {365, 478}, {810, 501}, {964, 486}, {1160, 437}})
		return
	}
	drawLandscape(s, scene, 178, []point{{-14, 474}, {118, 513}, {240, 452}, {680, 501}, {808, 486}, {920, 437}})
}

func drawLandscape(s *graphics.Canvas, scene scenery, sunX int, peaks []point) {
	width, height := s.Size().X, s.Size().Y
	c := landscapes[scene]
	// Keep the constellations, ridgeline and tree silhouettes in place.
	rng := rand.New(rand.NewPCG(7, 13))
	for y := 0; y < height; y += 4 {
		t := min(1, float64(y)/520)
		s.FillRectangle(0, y, width-1, y+3, scene.skyColor(t))
	}
	if scene == aurora {
		northernLights(s)
	}
	for range 170 {
		x, y := rng.IntN(width), rng.IntN(450)
		bright := rng.IntN(6) == 0
		if scene == sunrise && y > 200 {
			continue
		}
		s.FillRectangle(x, y, x+1, y+1, lilac)
		if bright {
			s.FillRectangle(x-3, y, x+4, y+1, ivory)
			s.FillRectangle(x, y-4, x+1, y+5, ivory)
		}
	}
	switch scene {
	case sunset:
		s.FillCircle(sunX, 463, 38, 0xffaa84)
		s.FillCircle(sunX, 463, 32, 0xffde98)
	case moonlight:
		moonlitSky(s)
	case sunrise:
		morningSky(s)
	case glitch:
		s.FillCircle(171, 463, 38, 0x28f4ff)
		s.FillCircle(185, 463, 38, 0xff165e)
		s.FillCircle(178, 463, 34, 0xfff38a)
	}

	for _, p := range peaks {
		for i := range 68 {
			y := p.y + 3*i
			x := p.x + 3*(rng.IntN(3)-1)
			s.FillRectangle(x-3*i, y, x, y+2, c.ridge)
			s.FillRectangle(x+1, y, x+3*i, y+2, c.shadow)
			if i < 16 {
				s.FillRectangle(x-3*i, y, x-3*i+min(i, 16-i)*5, y+2, c.snow)
			}
		}
	}
	for layer, ink := range c.pines {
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

func moonlitSky(s *graphics.Canvas) {
	// Leave the sky visible through the dark side of the crescent.
	for y := -34; y <= 34; y += 2 {
		for x := -34; x <= 34; x += 2 {
			if x*x+y*y <= 34*34 && (x-14)*(x-14)+(y+12)*(y+12) > 31*31 {
				s.FillRectangle(102+x, 449+y, 103+x, 450+y, 0xfff3bf)
			}
		}
	}
	for _, p := range []point{{206, 432}, {22, 133}, {614, 322}, {873, 270}} {
		for i := range 28 {
			x, y := p.x+2*i, p.y-i
			s.FillRectangle(x, y, x+1, y+1, blend(ivory, s.GetPixel(x, y), float64(i)/28))
		}
		s.FillRectangle(p.x-4, p.y, p.x+5, p.y+1, ivory)
		s.FillRectangle(p.x, p.y-4, p.x+1, p.y+5, ivory)
	}
}

func northernLights(s *graphics.Canvas) {
	for band, ink := range []graphics.Color{0x967bff, 0x59ffcb} {
		for x := 0; x < s.Size().X; x += 4 {
			wave := float64(x)/42 + float64(band)
			base := 390 + band*50 + int(24*math.Sin(wave)+12*math.Sin(wave*2))
			h := 84 + int(30*math.Cos(wave*3)) + x%7*5
			for i := 0; i < h; i += 4 {
				y := base - i
				glow := (1 - float64(i)/float64(h)) * min(1, float64(i)/16)
				s.FillRectangle(x, y, x+3, y+3, blend(s.GetPixel(x, y), ink, glow))
			}
		}
	}
}

func morningSky(s *graphics.Canvas) {
	s.FillCircle(124, 483, 55, 0xffb565)
	s.FillCircle(124, 483, 48, 0xffefab)
	for _, p := range []point{{-12, 425}, {62, 461}, {193, 435}, {597, 409}, {844, 423}} {
		s.FillRectangle(p.x, p.y, p.x+86, p.y+5, 0xff977d)
		s.FillRectangle(p.x+15, p.y-5, p.x+49, p.y, 0xff977d)
		s.FillRectangle(p.x+10, p.y+6, p.x+98, p.y+8, 0xffd18b)
	}
}

const glitchTiles = "0123456789ABCDEF<>+-"

var (
	glitchCyanFont = newFont(0x28f4ff, gameTitle)
	glitchRedFont  = newFont(0xff165e, gameTitle)
	glitchColors   = [...]graphics.Color{
		glitchCyanFont.ink, glitchRedFont.ink, 0x975bff, 0x3c4eff, 0xffd636, 0x37f79f,
	}
	// DrawCanvas copies each tile immediately, so the next tile can reuse this canvas.
	glitchGlyph = newSpriteCanvas(glyphWidth, glyphHeight)
)

// Corrupt the title and landscape before any gameplay UI is drawn.
func corruptSky(s *graphics.Canvas) {
	const tileSize = 16
	const fieldMargin = 24
	rng := rand.New(rand.NewPCG(0xff, 0))
	size := s.Size()
	ox, oy := (size.X-width)/2, (size.Y-height)/2
	for y := 0; y < size.Y; y += tileSize {
		// Protect the entire band from the left edge through the title.
		titleRow := y+tileSize > oy+titleTop && y < oy+titleTop+titleHeight
		for x := 0; x < size.X; x += tileSize {
			if x >= ox+left-fieldMargin && x < ox+left+cols*cell+fieldMargin {
				continue
			}
			if x < ox+titleLeft+titleWidth && (titleRow || x >= ox+tileSize*rng.IntN(7)) {
				continue
			}
			if rng.IntN(3) == 0 {
				continue
			}
			ink := glitchColors[rng.IntN(len(glitchColors))]
			if rng.IntN(5) == 0 {
				s.FillRectangle(x, y, x+tileSize-1, y+tileSize-1, ink)
				ink = night
			}
			ch := glitchTiles[rng.IntN(len(glitchTiles))]
			drawGlyph(glitchGlyph, glyphs[rune(ch)], ink)
			s.DrawCanvas(x+tileSize/2-glyphWidth, y+tileSize/2-glyphHeight, glitchGlyph, 2)
		}
	}

	// Shift scanlines in short bursts, including the logo and the sun.
	for _, strip := range []struct{ y, h, dx int }{
		{28, 4, 18}, {85, 6, 10}, {103, 3, -14}, {147, 8, 34},
		{235, 5, -24}, {375, 4, 16}, {438, 6, -12}, {464, 9, 24},
		{478, 3, -20}, {510, 5, 10}, {588, 6, -26},
	} {
		for y := strip.y; y < strip.y+strip.h; y++ {
			var line [versusWidth]graphics.Color
			for x := range size.X {
				line[x] = s.GetPixel(x, y)
			}
			for x, ink := range line[:size.X] {
				s.Pixel((x+strip.dx+size.X)%size.X, y, ink)
			}
		}
	}
}
