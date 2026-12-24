package main

import (
	"bytes"
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

// Reproduce the original six-column advance without using the face's metrics.
func checkLettering(t *testing.T, got *graphics.Canvas, center, top, scale int, text string, ink graphics.Color) {
	t.Helper()
	size := got.Size()
	want := newSpriteCanvas(size.X, size.Y)
	want.ClearTransparent()
	left := center - (6*len(text)-1)*scale/2
	for _, ch := range text {
		for y, row := range glyphs[ch] {
			for x := range 5 {
				if row&(16>>x) != 0 {
					px, py := left+x*scale, top+y*scale
					want.FillRectangle(px, py, px+scale-1, py+scale-1, ink)
				}
			}
		}
		left += 6 * scale
	}
	a, b := make([]byte, size.X*size.Y*4), make([]byte, size.X*size.Y*4)
	got.ReadPixels(a)
	want.ReadPixels(b)
	if !bytes.Equal(a, b) {
		t.Errorf("%q at %d× differs from the original glyph placement", text, scale)
	}
}

func TestLettering(t *testing.T) {
	const text = " ABCDEFGHIJKLMNOPQRSTUVWXYZ  0123456789+?-.,<>^v "
	for _, scale := range []int{1, 2, 3, 6} {
		size := image.Pt((6*len(text)-1)*scale, 7*scale)
		if got := graphics.TextSizeWithStyle(text, textStyle(scale)); got != size {
			t.Fatalf("size at %d× = %v, want %v", scale, got, size)
		}
		s := newSpriteCanvas(size.X, size.Y)
		s.ClearTransparent()
		label(s, size.X/2, 0, scale, text, lilac)
		checkLettering(t, s, size.X/2, 0, scale, text, lilac)
	}
}

func TestScoreFieldFit(t *testing.T) {
	const center = 32
	s := newSpriteCanvas(65, 25)
	for _, tc := range []struct {
		text         string
		width, scale int
	}{
		{"9", 51, 3}, {"10", 51, 3}, {"999", 51, 3},
		{"1000", 51, 2}, {"9999", 51, 2}, {"10000", 51, 1},
		{"999", 50, 2}, {"1000", 46, 2}, {"1000", 45, 1},
	} {
		s.ClearTransparent()
		scoreField(s, center, 2, 3, tc.width, tc.text, gold)
		checkLettering(t, s, center, 2, tc.scale, tc.text, gold)
	}
}

func TestLetteringAllocations(t *testing.T) {
	s := newSpriteCanvas(240, 56)
	if n := testing.AllocsPerRun(100, func() {
		scoreField(s, 120, 2, 3, 51, "1000", ivory)
		drawTitle(s, glitch)
	}); n != 0 {
		t.Fatalf("score measurement and lettering allocated %g times per run", n)
	}
}
