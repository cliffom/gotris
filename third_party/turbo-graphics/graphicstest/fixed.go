// Package graphicstest drives fixed-rate animations in tests and benchmarks
// without opening a window, reading hardware or waiting for real time.
package graphicstest

import (
	"errors"
	"image"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/internal/animation"
)

// Sample describes one display frame. Its zero value is focused with no
// controls down, the pointer at (0, 0) and no connected gamepad.
// Supply the complete held state each frame. Slices may be reused as soon
// as Frame returns. Unknown keys and buttons are ignored.
type Sample struct {
	// Unfocused pauses sampling until the next focused frame.
	Unfocused bool
	Keys      []graphics.Key
	// Mouse coordinates use canvas pixels. Use a negative value for outside.
	MouseX, MouseY float64
	MouseButtons   []graphics.MouseButton

	// Connected selects a standard gamepad. Leave false for a disconnect.
	Connected bool
	Buttons   []graphics.GamepadButton
	// Stick axes range from -1 to 1, positive right and down.
	LeftX, LeftY, RightX, RightY float64
	// Trigger pressures (0 to 1) are independent of digital button samples.
	LeftTrigger, RightTrigger float64
}

// Fixed drives one animation. Use one goroutine per driver and canvas.
// Do not call Frame or Reset from this driver's update or draw callbacks.
type Fixed struct {
	loop *animation.Loop
	size image.Point
}

// NewFixed prepares the same callbacks as [graphics.Canvas.AnimateFixed].
// Use a canvas created by [graphics.New], a rate from 1 to 240 and two
// non-nil callbacks. The first focused Frame starts the clock and buffers
// input without updating or drawing. Paint the initial picture yourself.
func NewFixed(c *graphics.Canvas, hz int, update func(graphics.Input) bool, draw func()) (*Fixed, error) {
	var next func(animation.Input) bool
	if update != nil {
		next = func(in animation.Input) bool { return update(graphics.Input(in)) }
	}
	loop, err := animation.NewFixed(hz, next, draw)
	if err != nil {
		return nil, err
	}
	size := c.Size()
	if size == (image.Point{}) {
		return nil, errors.New("graphicstest: create a canvas with graphics.New")
	}
	return &Fixed{loop: &loop, size: size}, nil
}

// Frame supplies the current held controls at one display timestamp.
// Supply times in nondecreasing order. Frame calls update and draw
// synchronously and returns false when update stops the animation.
// Further calls return false without invoking callbacks until Reset.
func (d *Fixed) Frame(now time.Time, s Sample) bool {
	raw := animation.Sample{X: s.MouseX, Y: s.MouseY, Pad: animation.PadSample{
		Connected:   s.Connected,
		Left:        animation.Stick{X: s.LeftX, Y: s.LeftY},
		Right:       animation.Stick{X: s.RightX, Y: s.RightY},
		LeftTrigger: s.LeftTrigger, RightTrigger: s.RightTrigger,
	}}
	for _, k := range s.Keys {
		if animation.Key(k) < animation.Escape {
			raw.Down |= animation.KeyBit(animation.Key(k))
		}
	}
	for _, b := range s.MouseButtons {
		raw.Down |= animation.MouseBit(animation.MouseButton(b))
	}
	for _, b := range s.Buttons {
		raw.Pad.Down |= animation.ButtonBit(animation.GamepadButton(b))
	}
	return d.loop.Frame(now, !s.Unfocused, raw, d.size)
}

// Reset clears timing, input and termination state, then primes the clock
// as if Frame(start, Sample{}) had run on a new driver. It leaves the
// callbacks, canvas pixels and your game state alone.
func (d *Fixed) Reset(start time.Time) {
	d.loop.Reset(start)
}
