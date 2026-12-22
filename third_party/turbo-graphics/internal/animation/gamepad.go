package animation

// GamepadButton identifies a position on the standard gamepad layout.
type GamepadButton uint8

// Face buttons are named by position, regardless of the printed labels.
// The stick buttons are clicks. The triggers also have analog values.
const (
	ButtonSouth GamepadButton = iota
	ButtonEast
	ButtonWest
	ButtonNorth
	ButtonLeftShoulder
	ButtonRightShoulder
	ButtonLeftTrigger
	ButtonRightTrigger
	ButtonBack
	ButtonStart
	ButtonLeftStick
	ButtonRightStick
	ButtonDPadUp
	ButtonDPadDown
	ButtonDPadLeft
	ButtonDPadRight
	ButtonGuide
)

// Buttons holds a bit per standard gamepad button.
type Buttons uint32

// ButtonBit returns the bit for b, or zero for an unknown button.
func ButtonBit(b GamepadButton) Buttons {
	if b > ButtonGuide {
		return 0
	}
	return 1 << b
}

// Stick holds the two axes of a standard gamepad stick.
type Stick struct{ X, Y float64 }

// PadSample contains the current standard gamepad readings.
type PadSample struct {
	Left, Right               Stick
	LeftTrigger, RightTrigger float64
	Down                      Buttons
	Connected                 bool
}

// Gamepad is a snapshot of standard controller input. Its zero value is
// disconnected. A disconnect can still report releases for one callback.
type Gamepad struct {
	sample            PadSample
	pressed, released Buttons
	disconnected      bool
}

// Gamepad returns the first standard controller found. It stays selected
// until lost, with one disconnected sample before selecting a replacement.
// Controls held on connection or focus return must come back to neutral first.
func (in *Input) Gamepad() Gamepad { return in.pad }

// Connected reports whether a standard controller is selected.
func (p *Gamepad) Connected() bool { return p.sample.Connected }

// Disconnected reports a loss of the selected controller once. With
// fixed-rate animation, Connected can also be true if a controller
// reconnected before the next tick.
func (p *Gamepad) Disconnected() bool { return p.disconnected }

// Down reports whether the button is held in the latest sample.
func (p *Gamepad) Down(b GamepadButton) bool { return p.sample.Down&ButtonBit(b) != 0 }

// Pressed reports a press once, even if the button is now up.
func (p *Gamepad) Pressed(b GamepadButton) bool { return p.pressed&ButtonBit(b) != 0 }

// Released reports a release once, including after disconnection or loss of focus.
func (p *Gamepad) Released(b GamepadButton) bool { return p.released&ButtonBit(b) != 0 }

// LeftStick returns axes from -1 to 1, positive right and down. Center is
// (0, 0). Allow for drift, e.g. move right only when x > 0.35.
func (p *Gamepad) LeftStick() (x, y float64) { return p.sample.Left.X, p.sample.Left.Y }

// RightStick uses the same range and directions as LeftStick.
func (p *Gamepad) RightStick() (x, y float64) { return p.sample.Right.X, p.sample.Right.Y }

// Triggers returns pressures from 0 (released) to 1 (fully pressed).
func (p *Gamepad) Triggers() (left, right float64) {
	return p.sample.LeftTrigger, p.sample.RightTrigger
}

type gamepadState struct {
	connected             bool
	down, blocked         Buttons
	blockLeft, blockRight bool
}

// Allow for resting noise only when deciding whether to re-enable a
// control. Leave ordinary movement thresholds to the game.
const (
	stickCenter = 0.15
	triggerRest = 0.05
)

func (v Stick) centered() bool {
	return v.X*v.X+v.Y*v.Y <= stickCenter*stickCenter
}

func (s *gamepadState) filter(raw PadSample, paused bool) Gamepad {
	if !raw.Connected {
		p := Gamepad{released: s.down, disconnected: s.connected}
		s.connected, s.down = false, 0
		return p
	}

	// Keep each trigger's analog and digital readings blocked together,
	// even if the button switches off before the trigger is fully released.
	held := raw.Down
	if raw.LeftTrigger > triggerRest {
		held |= ButtonBit(ButtonLeftTrigger)
	}
	if raw.RightTrigger > triggerRest {
		held |= ButtonBit(ButtonRightTrigger)
	}
	reset := paused || !s.connected
	if reset {
		s.blocked = held
	}
	if reset || s.blockLeft {
		s.blockLeft = !raw.Left.centered()
		raw.Left = Stick{}
	}
	if reset || s.blockRight {
		s.blockRight = !raw.Right.centered()
		raw.Right = Stick{}
	}
	if reset || s.blocked&ButtonBit(ButtonLeftTrigger) != 0 {
		raw.LeftTrigger = 0
	}
	if reset || s.blocked&ButtonBit(ButtonRightTrigger) != 0 {
		raw.RightTrigger = 0
	}
	s.blocked &= held
	raw.Down &^= s.blocked
	p := Gamepad{sample: raw, pressed: raw.Down &^ s.down, released: s.down &^ raw.Down}
	s.connected, s.down = true, raw.Down
	return p
}
