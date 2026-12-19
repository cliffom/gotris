package main

import (
	"runtime"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/hajimehoshi/ebiten/v2"
)

const vsyncRestoreDelay = 100 * time.Millisecond

// On macOS, waiting for display sync can add a frame after a tap has
// already been drawn. Turbo Graphics caps the focused window at maxFPS.
type controllerDisplay struct {
	restore *time.Timer
}

func (d *controllerDisplay) update(connected bool) {
	if runtime.GOOS != "darwin" {
		return
	}
	if !connected {
		if d.restore != nil {
			d.restore.Stop()
			d.restore = nil
			ebiten.SetVsyncEnabled(true)
		}
		return
	}

	// Turbo suspends updates on focus loss. Restore VSync if the
	// connected controller stops receiving focused updates.
	if d.restore == nil {
		d.restore = time.AfterFunc(vsyncRestoreDelay, func() { ebiten.SetVsyncEnabled(true) })
	} else {
		d.restore.Reset(vsyncRestoreDelay)
	}
	if ebiten.IsVsyncEnabled() {
		ebiten.SetVsyncEnabled(false)
	}
}

// Use physical positions on the standard layout, independent of the labels
// printed on a particular controller.
type padButtons uint32

const (
	padLeft  padButtons = 1 << graphics.ButtonDPadLeft
	padRight padButtons = 1 << graphics.ButtonDPadRight
	padDown  padButtons = 1 << graphics.ButtonDPadDown
	padUp    padButtons = 1 << graphics.ButtonDPadUp
	padA     padButtons = 1 << graphics.ButtonSouth
	padB     padButtons = 1 << graphics.ButtonEast
	padX     padButtons = 1 << graphics.ButtonWest
	padY     padButtons = 1 << graphics.ButtonNorth
	padLB    padButtons = 1 << graphics.ButtonLeftShoulder
	padRB    padButtons = 1 << graphics.ButtonRightShoulder
	padRT    padButtons = 1 << graphics.ButtonRightTrigger
	padBack  padButtons = 1 << graphics.ButtonBack
	padStart padButtons = 1 << graphics.ButtonStart
)

type padInput struct {
	pressed, held padButtons
	disconnected  bool
}

func samplePad(pad graphics.Gamepad) padInput {
	// A loss can be buffered until after another pad has connected.
	// Discard any button edges from the previous device on that tick.
	if !pad.Connected() || pad.Disconnected() {
		return padInput{disconnected: pad.Disconnected()}
	}
	return sampleButtons(pad.Pressed, pad.Down)
}

func sampleButtons(pressed, down func(graphics.GamepadButton) bool) padInput {
	var input padInput
	// Include unbound buttons so they still interrupt the unlock sequence.
	for b := graphics.ButtonSouth; b <= graphics.ButtonGuide; b++ {
		if pressed(b) {
			input.pressed |= 1 << b
		}
		if down(b) {
			input.held |= 1 << b
		}
	}
	return input
}
