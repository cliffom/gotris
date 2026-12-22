package main

import (
	"time"

	graphics "github.com/cliffom/turbo-graphics"
)

const portraitWidth, portraitHeight = 112, 100

type playerPortrait struct {
	area       *graphics.Canvas
	flip       graphics.Flip
	sky        *graphics.Sprite
	scene      scenery
	drawn      gopherPose
	pauseTicks int
}

type gopherPose struct {
	face   gopherFace
	dx, dy int
	phase  int
}

func (m *match) pose(i int) gopherPose {
	if m.over() && !m.players[i].over {
		return gopherPose{face: cheering}
	}
	return m.players[i].pose(i)
}

// Gameplay reactions stay frozen under the pause animation.
func (g *game) pose(i int) gopherPose {
	if g.over {
		return gopherPose{face: knockedOut, dy: 4}
	}
	if remaining := g.cheerUntil - g.elapsed; remaining > 0 {
		age := animationTick(cheerDuration - remaining)
		p := gopherPose{face: cheering, phase: age / 8 % 2}
		// A big jump followed by a smaller one.
		if age < len(gopherBounce) {
			p.dy = gopherBounce[age] * 3 / 2
		} else if t := age - 24; t >= 0 && t < len(gopherBounce) {
			p.dy = gopherBounce[t]
		}
		return p
	}

	tick := animationTick(g.elapsed)
	// Only locked cells count, including any above the visible field.
	for _, cells := range g.board[:hiddenRows+5] {
		if cells != (row{}) {
			t := (tick + i*29) % updateHz
			p := gopherPose{face: nervous, phase: t / 6}
			if t < 18 {
				p.dx = 2 - 4*(t/3%2)
			}
			return p
		}
	}
	if i == 0 {
		return gopherPose{face: blink(tick, 122, 271)}
	}
	return gopherPose{face: blink(tick, 166, 223)}
}

func animationTick(elapsed time.Duration) int {
	return int((elapsed*updateHz + time.Second/2) / time.Second)
}

var sparkle = graphics.MustNewSprite([]string{
	"  g  ",
	" gwg ",
	"gwwwg",
	" gwg ",
	"  g  ",
}, map[rune]graphics.Color{'g': gold, 'w': ivory})

var sweat = graphics.MustNewSprite([]string{
	"  h  ",
	"  h  ",
	" hhh ",
	" hhb ",
	"hwhbb",
	"hhbbs",
	" bbs ",
}, map[rune]graphics.Color{'h': 0x92edff, 'w': ivory, 'b': 0x29c6ed, 's': 0x1686b7})

// Save the bare sky after the landscape and any glitch effects are drawn.
func (p *playerPortrait) saveSky(scene scenery) {
	if p.sky == nil || p.scene != scene {
		p.sky = p.area.Sprite()
		p.scene = scene
	}
}

// Count fixed updates independently from play time and the display rate.
func (p *playerPortrait) tickPause(paused bool) {
	if paused {
		p.pauseTicks++
	} else {
		p.pauseTicks = 0
	}
}

func (p *playerPortrait) sleepPose() gopherPose {
	t := p.pauseTicks
	if p.flip == graphics.FlipHorizontal {
		t = max(0, t-10)
	}
	if t < 24 {
		return gopherPose{face: halfEyes, dy: 1 + t/12}
	}
	// Settle into a slow breathing cycle, with a trail of rising Zs.
	t -= 24
	breath := [...]int{4, 4, 3, 2, 1, 1, 2, 3}
	return gopherPose{face: sleeping, dy: breath[t/18%len(breath)], phase: t / 6 % 24}
}

// Open sleepy eyes on three, blink on two and hop on one.
func wakePose(tick int) gopherPose {
	switch {
	case tick < 15:
		return gopherPose{face: sleeping, dy: 4, phase: 23}
	case tick < 45:
		return gopherPose{face: halfEyes, dy: 2}
	case tick < 2*updateHz:
		return gopherPose{face: blink(tick, updateHz+12, updateHz)}
	case tick < 2*updateHz+len(gopherBounce):
		age := tick - 2*updateHz
		return gopherPose{face: cheering, dy: gopherBounce[age], phase: age / 8 % 2}
	default:
		return gopherPose{face: openEyes}
	}
}

func (p *playerPortrait) draw(pose gopherPose, frames *gopherSprites, paused, full bool) bool {
	if paused {
		pose = p.sleepPose()
	}
	if !full && pose == p.drawn {
		return false
	}
	s := p.area
	s.DrawSprite(0, 0, p.sky, 1)
	s.DrawSpriteFlipped(17+pose.dx, 23+pose.dy, frames[pose.face], 3, p.flip)
	switch pose.face {
	case cheering:
		s.DrawSprite(4, 28+pose.dy, sparkle, 2-pose.phase)
		s.DrawSprite(97, 19+pose.dy, sparkle, 1+pose.phase)
	case nervous:
		x := 7
		if p.flip == graphics.FlipHorizontal {
			x = 95
		}
		s.DrawSprite(x, 35+pose.phase*3, sweat, 2)
	case sleeping:
		for i := range 3 {
			age := pose.phase - i*5
			if age < 0 || age >= 14 {
				continue
			}
			// Float past the outside ear, then drift over the head.
			x, y := 10, 48-age*3
			scale, ink := 1, lilacFont
			if age >= 9 {
				x += (age - 9) * 3
				y -= 4
				scale, ink = 2, ivoryFont
			}
			if p.flip == graphics.FlipHorizontal {
				x = portraitWidth - x
			}
			label(s, x, y, scale, "Z", ink)
		}
	}
	p.drawn = pose
	return true
}
