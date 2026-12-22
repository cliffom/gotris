package graphics

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/cliffom/turbo-graphics/internal/animation"
)

// Key identifies a physical key, independent of text entry or auto-repeat.
type Key uint8

// Keys available during animation. Escape is reserved for closing the window.
const (
	KeyLeft       = Key(animation.KeyLeft)
	KeyRight      = Key(animation.KeyRight)
	KeyUp         = Key(animation.KeyUp)
	KeyDown       = Key(animation.KeyDown)
	KeySpace      = Key(animation.KeySpace)
	KeyEnter      = Key(animation.KeyEnter)
	KeyShiftLeft  = Key(animation.KeyShiftLeft)
	KeyShiftRight = Key(animation.KeyShiftRight)
	KeyBackspace  = Key(animation.KeyBackspace)
	KeyTab        = Key(animation.KeyTab)
	KeyA          = Key(animation.KeyA)
	KeyB          = Key(animation.KeyB)
	KeyC          = Key(animation.KeyC)
	KeyD          = Key(animation.KeyD)
	KeyE          = Key(animation.KeyE)
	KeyF          = Key(animation.KeyF)
	KeyG          = Key(animation.KeyG)
	KeyH          = Key(animation.KeyH)
	KeyI          = Key(animation.KeyI)
	KeyJ          = Key(animation.KeyJ)
	KeyK          = Key(animation.KeyK)
	KeyL          = Key(animation.KeyL)
	KeyM          = Key(animation.KeyM)
	KeyN          = Key(animation.KeyN)
	KeyO          = Key(animation.KeyO)
	KeyP          = Key(animation.KeyP)
	KeyQ          = Key(animation.KeyQ)
	KeyR          = Key(animation.KeyR)
	KeyS          = Key(animation.KeyS)
	KeyT          = Key(animation.KeyT)
	KeyU          = Key(animation.KeyU)
	KeyV          = Key(animation.KeyV)
	KeyW          = Key(animation.KeyW)
	KeyX          = Key(animation.KeyX)
	KeyY          = Key(animation.KeyY)
	KeyZ          = Key(animation.KeyZ)
	Key0          = Key(animation.Key0)
	Key1          = Key(animation.Key1)
	Key2          = Key(animation.Key2)
	Key3          = Key(animation.Key3)
	Key4          = Key(animation.Key4)
	Key5          = Key(animation.Key5)
	Key6          = Key(animation.Key6)
	Key7          = Key(animation.Key7)
	Key8          = Key(animation.Key8)
	Key9          = Key(animation.Key9)
	keyEscape     = Key(animation.Escape)
)

// MouseButton identifies a button on the pointing device.
type MouseButton uint8

// Mouse buttons available during animation.
const (
	MouseLeft   = MouseButton(animation.MouseLeft)
	MouseRight  = MouseButton(animation.MouseRight)
	MouseMiddle = MouseButton(animation.MouseMiddle)
)

// Keep the public key and button numbers independent of the window backend.
var keyCodes = [...]ebiten.Key{
	KeyLeft:       ebiten.KeyArrowLeft,
	KeyRight:      ebiten.KeyArrowRight,
	KeyUp:         ebiten.KeyArrowUp,
	KeyDown:       ebiten.KeyArrowDown,
	KeySpace:      ebiten.KeySpace,
	KeyEnter:      ebiten.KeyEnter,
	KeyShiftLeft:  ebiten.KeyShiftLeft,
	KeyShiftRight: ebiten.KeyShiftRight,
	KeyBackspace:  ebiten.KeyBackspace,
	KeyTab:        ebiten.KeyTab,
	KeyA:          ebiten.KeyA,
	KeyB:          ebiten.KeyB,
	KeyC:          ebiten.KeyC,
	KeyD:          ebiten.KeyD,
	KeyE:          ebiten.KeyE,
	KeyF:          ebiten.KeyF,
	KeyG:          ebiten.KeyG,
	KeyH:          ebiten.KeyH,
	KeyI:          ebiten.KeyI,
	KeyJ:          ebiten.KeyJ,
	KeyK:          ebiten.KeyK,
	KeyL:          ebiten.KeyL,
	KeyM:          ebiten.KeyM,
	KeyN:          ebiten.KeyN,
	KeyO:          ebiten.KeyO,
	KeyP:          ebiten.KeyP,
	KeyQ:          ebiten.KeyQ,
	KeyR:          ebiten.KeyR,
	KeyS:          ebiten.KeyS,
	KeyT:          ebiten.KeyT,
	KeyU:          ebiten.KeyU,
	KeyV:          ebiten.KeyV,
	KeyW:          ebiten.KeyW,
	KeyX:          ebiten.KeyX,
	KeyY:          ebiten.KeyY,
	KeyZ:          ebiten.KeyZ,
	Key0:          ebiten.KeyDigit0,
	Key1:          ebiten.KeyDigit1,
	Key2:          ebiten.KeyDigit2,
	Key3:          ebiten.KeyDigit3,
	Key4:          ebiten.KeyDigit4,
	Key5:          ebiten.KeyDigit5,
	Key6:          ebiten.KeyDigit6,
	Key7:          ebiten.KeyDigit7,
	Key8:          ebiten.KeyDigit8,
	Key9:          ebiten.KeyDigit9,
	keyEscape:     ebiten.KeyEscape,
}

var mouseCodes = [...]ebiten.MouseButton{
	MouseLeft:   ebiten.MouseButtonLeft,
	MouseRight:  ebiten.MouseButtonRight,
	MouseMiddle: ebiten.MouseButtonMiddle,
}

func keyBit(key Key) animation.Controls { return animation.KeyBit(animation.Key(key)) }
func mouseBit(button MouseButton) animation.Controls {
	return animation.MouseBit(animation.MouseButton(button))
}

// Input is a snapshot for one animation callback. Snapshots are safe to keep.
// With [Canvas.AnimateFixed], the first tick in a batch receives all observed
// transitions since the last tick. A tap can report both pressed and released
// with no button held. Later ticks see only the latest held state and positions.
type Input animation.Input

// Read the public method's value receiver in place. Converting the whole
// snapshot by value for each query can copy it even after inlining.
func (in *Input) snapshot() *animation.Input { return (*animation.Input)(in) }

// Convert between named snapshot types at the callback boundary. Preserve
// nil so the loop can distinguish static windows and missing updates.
func wrapUpdate(update func(Input) bool) func(animation.Input) bool {
	if update == nil {
		return nil
	}
	return func(in animation.Input) bool { return update(Input(in)) }
}

// Interrupted reports a return to focus or, with [Canvas.AnimateFixed],
// a gap longer than 250 ms. It lasts one callback. The program decides
// whether to pause play.
func (in Input) Interrupted() bool { return in.snapshot().Interrupted() }

// KeyDown reports whether key is held in the latest sample.
func (in Input) KeyDown(key Key) bool { return in.snapshot().KeyDown(animation.Key(key)) }

// KeyPressed reports a press once, even if the key has since been released.
func (in Input) KeyPressed(key Key) bool { return in.snapshot().KeyPressed(animation.Key(key)) }

// KeyReleased reports a release once, including after losing focus.
func (in Input) KeyReleased(key Key) bool { return in.snapshot().KeyReleased(animation.Key(key)) }

// MousePosition returns the logical pixel under the pointer, or (0, 0, false)
// outside the canvas, including the margins of a resized window.
func (in Input) MousePosition() (x, y int, inside bool) { return in.snapshot().MousePosition() }

// MouseDown reports a held button, including during a drag outside the canvas.
// A press that starts outside the canvas is ignored until release.
func (in Input) MouseDown(button MouseButton) bool {
	return in.snapshot().MouseDown(animation.MouseButton(button))
}

// MousePressed reports a button press once, even if the button is now up.
func (in Input) MousePressed(button MouseButton) bool {
	return in.snapshot().MousePressed(animation.MouseButton(button))
}

// MouseReleased reports a release once, including after losing focus.
func (in Input) MouseReleased(button MouseButton) bool {
	return in.snapshot().MouseReleased(animation.MouseButton(button))
}

func readControls(static bool) animation.Sample {
	var raw animation.Sample
	if static {
		readKey(&raw, keyEscape)
		return raw
	}
	raw.X, raw.Y = ebiten.CursorPositionF()
	for key := range keyCodes {
		readKey(&raw, Key(key))
	}
	for button, code := range mouseCodes {
		if ebiten.IsMouseButtonPressed(code) {
			bit := mouseBit(MouseButton(button))
			raw.Down |= bit
			if inpututil.IsMouseButtonJustPressed(code) {
				raw.Pressed |= bit
			}
		}
	}
	return raw
}

func readKey(raw *animation.Sample, key Key) {
	code := keyCodes[key]
	if ebiten.IsKeyPressed(code) {
		raw.Down |= keyBit(key)
		if inpututil.IsKeyJustPressed(code) {
			raw.Pressed |= keyBit(key)
		}
	}
}
