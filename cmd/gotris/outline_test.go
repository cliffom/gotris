package main

import (
	"bytes"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

// Compare styled outlines with the original paired strokes, including alpha.
func TestStyledOutlines(t *testing.T) {
	for _, center := range []int{14, 6, 22} {
		got, want := newSpriteCanvas(28, 28), newSpriteCanvas(28, 28)
		check := func(name string) {
			t.Helper()
			var a, b [28 * 28 * 4]byte
			got.ReadPixels(a[:])
			want.ReadPixels(b[:])
			if !bytes.Equal(a[:], b[:]) {
				t.Errorf("%s differs at center %d", name, center)
			}
		}

		got.ClearTransparent()
		want.ClearTransparent()
		x := center - 11
		got.DrawSprite(x, x, ghostSprite, 1)
		style := graphics.LineStyle{Pattern: graphics.LineDashed}
		for _, edge := range []int{0, 1, 20, 21} {
			want.LineWithStyle(x+1, x+edge, x+20, x+edge, style, ivory)
			want.LineWithStyle(x+edge, x+1, x+edge, x+20, style, ivory)
		}
		check("ghost")

		buttons := []struct {
			name   string
			button padButtons
			dx, dy int
		}{{"A", padA, 0, 8}, {"B", padB, 8, 0}, {"X", padX, -8, 0}, {"Y", padY, 0, -8}}
		for _, active := range buttons {
			got.ClearTransparent()
			want.ClearTransparent()
			drawPadIcon(got, center, center, active.button)
			for _, pos := range buttons {
				cx, cy := center+pos.dx, center+pos.dy
				if pos.button == active.button {
					want.FillCircle(cx, cy, 4, gold)
				} else {
					want.Circle(cx, cy, 3, 0x8185b8)
					want.Circle(cx, cy, 2, 0x8185b8)
				}
			}
			check(active.name)
		}
	}
}
