// Package viewport maps a logical canvas to window points and back.
package viewport

import (
	"image"
	"math"
)

// InitialSize limits the requested window to leave room for desktop controls.
// Both canvas and display dimensions are positive. A zero request means 1×.
func InitialSize(canvas, display image.Point, requested int, integer bool) image.Point {
	const displayFraction = 0.8
	// Limit the scale before multiplying, even for a request of MaxInt.
	scale := min(float64(max(1, requested)), displayFraction*float64(display.X)/float64(canvas.X),
		displayFraction*float64(display.Y)/float64(canvas.Y))
	if integer && scale >= 1 {
		scale = math.Floor(scale)
	}
	return image.Pt(max(1, int(math.Round(float64(canvas.X)*scale))),
		max(1, int(math.Round(float64(canvas.Y)*scale))))
}

// FitScale delegates aspect fitting and pointer conversion to the window backend.
const FitScale = 0

// View describes the render target and the transform from canvas pixels
// to that target. A zero View leaves pointer coordinates unchanged.
type View struct {
	Size   image.Point
	Scale  int
	Offset image.Point
}

// Layout centers the largest integer multiple of a positive canvas that
// fits the window. Smooth scaling and windows smaller than 1× use FitScale.
func Layout(canvas, window image.Point, integer bool) View {
	if integer {
		scale := min(window.X/canvas.X, window.Y/canvas.Y)
		if scale >= 1 {
			return View{Size: window, Scale: scale, Offset: window.Sub(canvas.Mul(scale)).Div(2)}
		}
	}
	return View{Size: canvas, Scale: FitScale}
}

// CanvasPoint inverts the drawing transform. Retain fractional coordinates
// so a point just outside the canvas stays outside during hit testing.
func (v View) CanvasPoint(x, y float64) (float64, float64) {
	if v.Scale == FitScale {
		return x, y
	}
	return (x - float64(v.Offset.X)) / float64(v.Scale), (y - float64(v.Offset.Y)) / float64(v.Scale)
}
