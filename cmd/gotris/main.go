// Command gotris runs a falling-block game with Turbo Graphics.
package main

import (
	"log"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
)

const (
	updateHz = 60
	maxFPS   = 120
)

// Divide absolute tick times so 30 ticks are exactly 500 ms. Rounding every
// tick down to 16,666,666 ns would delay locking and level-one gravity.
func tickDuration(tick int) time.Duration {
	n := time.Duration(tick)
	return (n+1)*time.Second/updateHz - n*time.Second/updateHz
}

type gameLoop struct {
	g, drawn game
	screen   *graphics.Canvas
	input    playerInput
	display  controllerDisplay
	sounds   soundQueue
	tick     int
}

func (l *gameLoop) update(in graphics.Input) bool {
	pad := in.Gamepad()
	l.display.update(pad.Connected())
	dt := tickDuration(l.tick)
	l.tick = (l.tick + 1) % updateHz
	c := l.input.read(&l.g, dt, in.KeyPressed, in.KeyDown, samplePad(pad))
	c.interrupted = in.Interrupted()
	events := l.g.update(c, dt)
	if !l.g.muted {
		l.sounds.playEvents(events)
	} else if c.mute {
		l.sounds.stop()
	}
	return true
}

// A slow window frame can advance several ticks. Compare the final state
// against the last picture so changes from earlier ticks are retained.
func (l *gameLoop) draw() {
	l.g.redrawSince(l.screen, &l.drawn)
}

// redrawSince leaves before in sync with the retained canvas.
func (g *game) redrawSince(screen *graphics.Canvas, before *game) bool {
	// The canvas retains the last frame between moves.
	before.fall, before.placement = g.fall, g.placement
	if *before == *g {
		return false
	}
	drawChanges(screen, g, before)
	*before = *g
	return true
}

func main() {
	screen, err := graphics.New(width, height)
	if err != nil {
		log.Fatal(err)
	}
	loop := gameLoop{g: newGame(), screen: screen, sounds: make(soundQueue, 8)}
	draw(screen, &loop.g)
	loop.drawn = loop.g
	defer loop.display.update(false)
	go loop.sounds.run()
	defer close(loop.sounds)
	loop.input.shortcut.onUnlock = func() {
		if !loop.g.muted {
			loop.sounds.play(unlockSound)
		}
	}
	options := graphics.WindowOptions{Title: "Gotris", MaxFPS: maxFPS}
	if err := screen.AnimateFixed(updateHz, loop.update, loop.draw, options); err != nil {
		log.Fatal(err)
	}
}
