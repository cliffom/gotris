package graphics

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/cliffom/turbo-graphics/internal/animation"
)

// GamepadButton identifies a position on the standard gamepad layout.
type GamepadButton uint8

// Face buttons are named by position, regardless of the printed labels.
// The stick buttons are clicks. The triggers also have analog values.
const (
	ButtonSouth         = GamepadButton(animation.ButtonSouth)
	ButtonEast          = GamepadButton(animation.ButtonEast)
	ButtonWest          = GamepadButton(animation.ButtonWest)
	ButtonNorth         = GamepadButton(animation.ButtonNorth)
	ButtonLeftShoulder  = GamepadButton(animation.ButtonLeftShoulder)
	ButtonRightShoulder = GamepadButton(animation.ButtonRightShoulder)
	ButtonLeftTrigger   = GamepadButton(animation.ButtonLeftTrigger)
	ButtonRightTrigger  = GamepadButton(animation.ButtonRightTrigger)
	ButtonBack          = GamepadButton(animation.ButtonBack)
	ButtonStart         = GamepadButton(animation.ButtonStart)
	ButtonLeftStick     = GamepadButton(animation.ButtonLeftStick)
	ButtonRightStick    = GamepadButton(animation.ButtonRightStick)
	ButtonDPadUp        = GamepadButton(animation.ButtonDPadUp)
	ButtonDPadDown      = GamepadButton(animation.ButtonDPadDown)
	ButtonDPadLeft      = GamepadButton(animation.ButtonDPadLeft)
	ButtonDPadRight     = GamepadButton(animation.ButtonDPadRight)
	ButtonGuide         = GamepadButton(animation.ButtonGuide)
)

func buttonBit(b GamepadButton) animation.Buttons {
	return animation.ButtonBit(animation.GamepadButton(b))
}

// Gamepad is a snapshot of standard controller input. Its zero value is
// disconnected. A disconnect can still report releases for one callback.
type Gamepad animation.Gamepad

// As with Input, only the internal accessors borrow the receiver.
func (p *Gamepad) snapshot() *animation.Gamepad { return (*animation.Gamepad)(p) }

// Gamepad returns the first standard controller found. It stays selected
// until lost, with one disconnected sample before selecting a replacement.
// Controls held on connection or focus return must come back to neutral first.
func (in Input) Gamepad() Gamepad { return Gamepad(in.snapshot().Gamepad()) }

// Connected reports whether a standard controller is selected.
func (p Gamepad) Connected() bool { return p.snapshot().Connected() }

// Disconnected reports a loss of the selected controller once. With
// [Canvas.AnimateFixed], Connected can also be true if a controller
// reconnected before the next tick.
func (p Gamepad) Disconnected() bool { return p.snapshot().Disconnected() }

// Down reports whether the button is held in the latest sample.
func (p Gamepad) Down(b GamepadButton) bool {
	return p.snapshot().Down(animation.GamepadButton(b))
}

// Pressed reports a press once, even if the button is now up.
func (p Gamepad) Pressed(b GamepadButton) bool {
	return p.snapshot().Pressed(animation.GamepadButton(b))
}

// Released reports a release once, including after disconnection or loss of focus.
func (p Gamepad) Released(b GamepadButton) bool {
	return p.snapshot().Released(animation.GamepadButton(b))
}

// LeftStick returns axes from -1 to 1, positive right and down. Center is
// (0, 0). Allow for drift, e.g. move right only when x > 0.35.
func (p Gamepad) LeftStick() (x, y float64) { return p.snapshot().LeftStick() }

// RightStick uses the same range and directions as LeftStick.
func (p Gamepad) RightStick() (x, y float64) { return p.snapshot().RightStick() }

// Triggers returns pressures from 0 (released) to 1 (fully pressed).
func (p Gamepad) Triggers() (left, right float64) { return p.snapshot().Triggers() }

type gamepadReader struct {
	ids []ebiten.GamepadID
	id  ebiten.GamepadID
}

func (s *gamepadReader) selectPad(connected bool, ids []ebiten.GamepadID, mapped func(ebiten.GamepadID) bool) bool {
	if connected {
		// Let the game observe a disconnect even if another pad is ready.
		return slices.Contains(ids, s.id) && mapped(s.id)
	}
	for _, id := range ids {
		if mapped(id) {
			s.id = id
			return true
		}
	}
	return false
}

var standardButtons = [...]GamepadButton{
	ebiten.StandardGamepadButtonRightBottom:      ButtonSouth,
	ebiten.StandardGamepadButtonRightRight:       ButtonEast,
	ebiten.StandardGamepadButtonRightLeft:        ButtonWest,
	ebiten.StandardGamepadButtonRightTop:         ButtonNorth,
	ebiten.StandardGamepadButtonFrontTopLeft:     ButtonLeftShoulder,
	ebiten.StandardGamepadButtonFrontTopRight:    ButtonRightShoulder,
	ebiten.StandardGamepadButtonFrontBottomLeft:  ButtonLeftTrigger,
	ebiten.StandardGamepadButtonFrontBottomRight: ButtonRightTrigger,
	ebiten.StandardGamepadButtonCenterLeft:       ButtonBack,
	ebiten.StandardGamepadButtonCenterRight:      ButtonStart,
	ebiten.StandardGamepadButtonLeftStick:        ButtonLeftStick,
	ebiten.StandardGamepadButtonRightStick:       ButtonRightStick,
	ebiten.StandardGamepadButtonLeftTop:          ButtonDPadUp,
	ebiten.StandardGamepadButtonLeftBottom:       ButtonDPadDown,
	ebiten.StandardGamepadButtonLeftLeft:         ButtonDPadLeft,
	ebiten.StandardGamepadButtonLeftRight:        ButtonDPadRight,
	ebiten.StandardGamepadButtonCenterCenter:     ButtonGuide,
}

func (s *gamepadReader) read(connected bool) animation.PadSample {
	s.ids = ebiten.AppendGamepadIDs(s.ids[:0])
	if !s.selectPad(connected, s.ids, ebiten.IsStandardGamepadLayoutAvailable) {
		return animation.PadSample{}
	}

	// inpututil has already sampled the buttons for this update.
	var buttons [ebiten.StandardGamepadButtonMax + 1]ebiten.StandardGamepadButton
	var down animation.Buttons
	for _, b := range inpututil.AppendPressedStandardGamepadButtons(s.id, buttons[:0]) {
		down |= buttonBit(standardButtons[b])
	}
	return animation.PadSample{
		Connected: true, Down: down,
		Left: animation.Stick{
			X: ebiten.StandardGamepadAxisValue(s.id, ebiten.StandardGamepadAxisLeftStickHorizontal),
			Y: ebiten.StandardGamepadAxisValue(s.id, ebiten.StandardGamepadAxisLeftStickVertical),
		},
		Right: animation.Stick{
			X: ebiten.StandardGamepadAxisValue(s.id, ebiten.StandardGamepadAxisRightStickHorizontal),
			Y: ebiten.StandardGamepadAxisValue(s.id, ebiten.StandardGamepadAxisRightStickVertical),
		},
		LeftTrigger:  ebiten.StandardGamepadButtonValue(s.id, ebiten.StandardGamepadButtonFrontBottomLeft),
		RightTrigger: ebiten.StandardGamepadButtonValue(s.id, ebiten.StandardGamepadButtonFrontBottomRight),
	}
}
