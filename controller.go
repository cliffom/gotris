package main

import (
	"runtime"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// On macOS, waiting for display sync can add a frame after a tap has
// already been drawn. Let Gotris's frame clock pace the focused window.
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

	// Turbo stops calling Animate's callback when focus is lost, so our
	// frame clock can't limit background rendering. Restore VSync then.
	if d.restore == nil {
		d.restore = time.AfterFunc(maxFrameDelta, func() { ebiten.SetVsyncEnabled(true) })
	} else {
		d.restore.Reset(maxFrameDelta)
	}
	if ebiten.IsVsyncEnabled() {
		ebiten.SetVsyncEnabled(false)
	}
}

// Use physical positions on the standard layout, independent of the labels
// printed on a particular controller.
type padButtons uint32

const (
	padLeft  padButtons = 1 << ebiten.StandardGamepadButtonLeftLeft
	padRight padButtons = 1 << ebiten.StandardGamepadButtonLeftRight
	padDown  padButtons = 1 << ebiten.StandardGamepadButtonLeftBottom
	padUp    padButtons = 1 << ebiten.StandardGamepadButtonLeftTop
	padA     padButtons = 1 << ebiten.StandardGamepadButtonRightBottom
	padB     padButtons = 1 << ebiten.StandardGamepadButtonRightRight
	padX     padButtons = 1 << ebiten.StandardGamepadButtonRightLeft
	padY     padButtons = 1 << ebiten.StandardGamepadButtonRightTop
	padLB    padButtons = 1 << ebiten.StandardGamepadButtonFrontTopLeft
	padRB    padButtons = 1 << ebiten.StandardGamepadButtonFrontTopRight
	padRT    padButtons = 1 << ebiten.StandardGamepadButtonFrontBottomRight
	padBack  padButtons = 1 << ebiten.StandardGamepadButtonCenterLeft
	padStart padButtons = 1 << ebiten.StandardGamepadButtonCenterRight
)

type padInput struct {
	pressed, held padButtons
	disconnected  bool
}

type controller struct {
	ids               []ebiten.GamepadID
	id                ebiten.GamepadID
	connected         bool
	previous, blocked padButtons
}

// Turbo calls the animation callback inside Ebitengine's Update. Reuse the
// ID buffer and keep the same controller when another one connects.
func (p *controller) poll(resync bool) padInput {
	p.ids = ebiten.AppendGamepadIDs(p.ids[:0])
	return p.sample(p.ids, ebiten.IsStandardGamepadLayoutAvailable, heldButtons, resync)
}

// inpututil has already sampled the buttons for this update.
func heldButtons(id ebiten.GamepadID) padButtons {
	var buf [ebiten.StandardGamepadButtonMax + 1]ebiten.StandardGamepadButton
	var held padButtons
	for _, b := range inpututil.AppendPressedStandardGamepadButtons(id, buf[:0]) {
		held |= 1 << b
	}
	return held
}

func (p *controller) sample(ids []ebiten.GamepadID, mapped func(ebiten.GamepadID) bool,
	read func(ebiten.GamepadID) padButtons, resync bool) padInput {
	if p.connected && (!slices.Contains(ids, p.id) || !mapped(p.id)) {
		p.connected = false
		p.previous, p.blocked = 0, 0
		return padInput{disconnected: true}
	}
	if !p.connected {
		for _, id := range ids {
			if mapped(id) {
				p.id, p.connected = id, true
				resync = true
				break
			}
		}
		if !p.connected {
			return padInput{}
		}
	}

	held := read(p.id)
	// Don't hard drop, restart or repeat movement from buttons held across
	// connection or a long gap in focused callbacks.
	if resync {
		p.blocked = held
	}
	p.blocked &= held
	held &^= p.blocked
	pressed := held &^ p.previous
	p.previous = held
	return padInput{pressed: pressed, held: held}
}
