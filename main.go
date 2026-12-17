package main

import (
	"log"
	"time"

	"github.com/cliffom/turbo-go/graphics"
)

// Turbo Graphics reports physical key states. Repeat held arrows on a timer
// so movement feels the same on different displays.
type repeatKey struct {
	wait time.Duration
}

func (k *repeatKey) pressed(in graphics.Input, key graphics.Key, dt, delay, interval time.Duration) bool {
	if in.KeyPressed(key) {
		k.wait = delay
		return true
	}
	if !in.KeyDown(key) {
		return false
	}
	k.wait -= dt
	if k.wait > 0 {
		return false
	}
	k.wait = interval
	return true
}

func main() {
	screen, err := graphics.New(width, height)
	if err != nil {
		log.Fatal(err)
	}
	g := newGame()
	backdrop(screen)
	draw(screen, &g)
	previous := time.Now()
	var left, right, down repeatKey
	err = screen.Animate(func(in graphics.Input) bool {
		now := time.Now()
		// Animate skips frames while the window is unfocused.
		dt := min(now.Sub(previous), 100*time.Millisecond)
		previous = now
		const ms = time.Millisecond
		c := controls{
			start:   in.KeyPressed(graphics.KeyEnter),
			down:    down.pressed(in, graphics.KeyDown, dt, 55*ms, 55*ms),
			drop:    in.KeyPressed(graphics.KeySpace),
			hold:    in.KeyPressed(graphics.KeyC),
			pause:   in.KeyPressed(graphics.KeyP),
			restart: in.KeyPressed(graphics.KeyR),
		}
		if in.KeyPressed(graphics.KeyUp) || in.KeyPressed(graphics.KeyX) {
			c.rotate = clockwise
		}
		if in.KeyPressed(graphics.KeyZ) {
			c.rotate += counterclockwise
		}
		if left.pressed(in, graphics.KeyLeft, dt, 175*ms, 75*ms) {
			c.dx--
		}
		if right.pressed(in, graphics.KeyRight, dt, 175*ms, 75*ms) {
			c.dx++
		}
		before := g
		g.update(c, dt)
		// The canvas retains the last frame between moves.
		before.fall = g.fall
		before.placement = g.placement
		if before != g {
			draw(screen, &g)
		}
		return true
	})
	if err != nil {
		log.Fatal(err)
	}
}
