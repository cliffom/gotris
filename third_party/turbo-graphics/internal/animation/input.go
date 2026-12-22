package animation

import "image"

// Key identifies a physical key, independent of text entry or auto-repeat.
type Key uint8

// Keys available during animation. Escape is reserved for closing the window.
const (
	KeyLeft Key = iota
	KeyRight
	KeyUp
	KeyDown
	KeySpace
	KeyEnter
	KeyShiftLeft
	KeyShiftRight
	KeyBackspace
	KeyTab
	KeyA
	KeyB
	KeyC
	KeyD
	KeyE
	KeyF
	KeyG
	KeyH
	KeyI
	KeyJ
	KeyK
	KeyL
	KeyM
	KeyN
	KeyO
	KeyP
	KeyQ
	KeyR
	KeyS
	KeyT
	KeyU
	KeyV
	KeyW
	KeyX
	KeyY
	KeyZ
	Key0
	Key1
	Key2
	Key3
	Key4
	Key5
	Key6
	Key7
	Key8
	Key9
	Escape
)

// MouseButton identifies a button on the pointing device.
type MouseButton uint8

// Mouse buttons available during animation.
const (
	MouseLeft MouseButton = iota
	MouseRight
	MouseMiddle
)

// Controls holds a bit per key and mouse button.
// The keyboard and mouse fit in one word, with the mouse buttons after the keys.
type Controls uint64

// KeyBit returns the bit for a key, or zero for an unknown key.
func KeyBit(key Key) Controls {
	if key > Escape {
		return 0
	}
	return 1 << key
}

// MouseBit returns the bit for a button, or zero for an unknown button.
func MouseBit(button MouseButton) Controls {
	if button > MouseMiddle {
		return 0
	}
	return 1 << (int(Escape) + 1 + int(button))
}

// Input is a snapshot for one animation callback. Snapshots are safe to keep.
// With fixed-rate animation, the first tick in a batch receives all observed
// transitions since the last tick. A tap can report both pressed and released
// with no button held. Later ticks see only the latest held state and positions.
type Input struct {
	pad                     Gamepad
	down, pressed, released Controls
	x, y                    int
	inside, interrupted     bool
}

// Interrupted reports a return to focus or, with fixed-rate animation,
// a gap longer than 250 ms. It lasts one callback. The program decides
// whether to pause play.
func (in *Input) Interrupted() bool { return in.interrupted }

// KeyDown reports whether key is held in the latest sample.
func (in *Input) KeyDown(key Key) bool { return in.down&KeyBit(key) != 0 }

// KeyPressed reports a press once, even if the key has since been released.
func (in *Input) KeyPressed(key Key) bool { return in.pressed&KeyBit(key) != 0 }

// KeyReleased reports a release once, including after losing focus.
func (in *Input) KeyReleased(key Key) bool { return in.released&KeyBit(key) != 0 }

// MousePosition returns the logical pixel under the pointer, or (0, 0, false)
// outside the canvas, including the margins of a resized window.
func (in *Input) MousePosition() (x, y int, inside bool) { return in.x, in.y, in.inside }

// MouseDown reports a held button, including during a drag outside the canvas.
// A press that starts outside the canvas is ignored until release.
func (in *Input) MouseDown(button MouseButton) bool { return in.down&MouseBit(button) != 0 }

// MousePressed reports a button press once, even if the button is now up.
func (in *Input) MousePressed(button MouseButton) bool {
	return in.pressed&MouseBit(button) != 0
}

// MouseReleased reports a release once, including after losing focus.
func (in *Input) MouseReleased(button MouseButton) bool {
	return in.released&MouseBit(button) != 0
}

type inputState struct {
	pad             gamepadState
	down, blocked   Controls
	paused, sampled bool
}

// Sample contains one focused reading in logical canvas coordinates.
// A control can go up and come back down between consecutive updates.
// Keep the new press as well as the held state so separate strokes stay separate.
type Sample struct {
	Pad           PadSample
	Down, Pressed Controls
	X, Y          float64
}

func (s *inputState) filter(raw Sample, size image.Point) Input {
	var in Input
	// A window can start unfocused. Block its focus click without
	// announcing a return before the program has received any input.
	in.interrupted = s.paused && s.sampled
	s.sampled = true
	in.pad = s.pad.filter(raw.Pad, s.paused)
	// The window has converted the pointer to logical canvas coordinates.
	// Test before truncating so a fraction just left of zero stays outside.
	if raw.X >= 0 && raw.X < float64(size.X) && raw.Y >= 0 && raw.Y < float64(size.Y) {
		in.x, in.y, in.inside = int(raw.X), int(raw.Y), true
	}
	if s.paused {
		// Neither the click that brought us back nor a held key may start
		// an action. Report the old controls as released exactly once.
		s.blocked = raw.Down
		s.paused = false
	} else {
		s.blocked &= raw.Down &^ raw.Pressed
		if !in.inside {
			for button := range MouseMiddle + 1 {
				s.blocked |= (raw.Down&^s.down | raw.Pressed) & MouseBit(button)
			}
		}
	}
	in.down = raw.Down &^ s.blocked
	in.pressed = in.down & (^s.down | raw.Pressed)
	in.released = s.down & (^in.down | raw.Pressed)
	s.down = in.down
	return in
}
