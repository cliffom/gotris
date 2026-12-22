package graphics

import (
	"testing"
	"time"

	"github.com/cliffom/turbo-graphics/internal/animation"
	"github.com/hajimehoshi/ebiten/v2"
)

type closeCounter int

func (c *closeCounter) RequestClose() { (*c)++ }

func TestCloseRequests(t *testing.T) {
	canvas, err := New(16, 16)
	if err != nil {
		t.Fatal(err)
	}
	confirmed := false
	loop, err := animation.NewFixed(60, func(animation.Input) bool { return !confirmed }, func() {})
	if err != nil {
		t.Fatal(err)
	}
	var requests closeCounter
	w := window{canvas: *canvas, loop: loop, options: WindowOptions{CloseHandler: &requests}}
	escape := keyBit(keyEscape)
	now := time.Time{}
	poll := func(sample animation.Sample, closing bool) error {
		w.handleClose(&sample, closing, false)
		now = now.Add(time.Second / 120)
		return w.advance(now, true, sample)
	}
	if err := poll(animation.Sample{Down: escape, Pressed: escape}, false); err != nil || requests != 1 {
		t.Fatal("Escape between fixed updates should request a close")
	}
	for range 3 {
		if err := poll(animation.Sample{Down: escape}, false); err != nil || requests != 1 {
			t.Fatal("holding Escape should neither quit nor repeat")
		}
	}
	if err := poll(animation.Sample{}, true); err != nil || requests != 2 {
		t.Fatal("the desktop close button should issue the same request")
	}
	key := keyBit(KeyW)
	raw := animation.Sample{Down: key, Pressed: key}
	w.handleClose(&raw, false, true)
	if requests != 3 || raw.Down != 0 || raw.Pressed != 0 {
		t.Fatal("Command-W should request a close without passing W to the game")
	}
	confirmed = true
	for range 3 {
		if poll(animation.Sample{}, false) == ebiten.Termination {
			return
		}
	}
	t.Fatal("returning false from the fixed update should still close the window")
}
