// Command gotris runs a falling-block game with Turbo Graphics.
package main

import (
	_ "embed"
	"flag"
	"log"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
)

//go:embed icon.png
var iconPNG []byte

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
	renderer *renderer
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
	buttons := samplePad(pad)
	c := l.input.read(&l.g, dt, in.KeyPressed, in.KeyDown, buttons)
	c.interrupted = in.Interrupted()
	wasMuted := l.g.muted
	events := l.g.update(c, dt)
	if events.restarted && events.started {
		l.input = playerInput{shortcut: l.input.shortcut, usingPad: buttons.pressed&padA != 0}
	}
	if !l.g.muted {
		l.sounds.playEvents(events)
	} else if !wasMuted {
		l.sounds.stop()
	}
	return true
}

// A slow window frame can advance several ticks. Compare the final state
// against the last picture so changes from earlier ticks are retained.
func (l *gameLoop) draw() {
	l.renderer.redrawSince(&l.g, &l.drawn)
}

// These timers do not change board pixels. Portraits compare their own
// poses, so a blink or bounce can repaint just the portrait view.
func (before *game) syncTimers(g *game) {
	before.fall, before.placement = g.fall, g.placement
	before.elapsed, before.cheerUntil = g.elapsed, g.cheerUntil
}

// redrawSince leaves before in sync with the retained canvas.
func (r *renderer) redrawSince(g, before *game) bool {
	before.syncTimers(g)
	if *before == *g {
		return r.portrait.draw(g.pose(0), &blueGopher, g.paused, false)
	}
	r.drawChanges(g, before)
	*before = *g
	return true
}

func main() {
	versus := flag.Bool("versus", false, "select local PvP on the title screen")
	cpu := flag.Bool("cpu", false, "select VS CPU on the title screen")
	flag.Parse()
	setAppIcon()
	mode := soloMode
	if *cpu {
		mode = cpuMode
	} else if *versus {
		mode = pvpMode
	}
	screen, err := graphics.New(versusWidth, versusHeight)
	if err != nil {
		log.Fatal(err)
	}
	sounds := make(soundQueue, 8)
	go sounds.run()
	defer close(sounds)
	app := newArcade(screen, sounds, mode)
	defer app.solo.display.update(false)
	defer app.versus.display.update(false)
	app.draw()
	options := graphics.WindowOptions{Title: "Gotris", MaxFPS: maxFPS, HandleClose: true}
	if err := screen.AnimateFixed(updateHz, app.update, app.draw, options); err != nil {
		log.Fatal(err)
	}
}
