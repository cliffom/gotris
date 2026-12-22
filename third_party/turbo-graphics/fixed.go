package graphics

import "github.com/cliffom/turbo-graphics/internal/animation"

// AnimateFixed runs update at hz ticks per second (1–240) and calls draw
// once after each batch of updates. Both callbacks are required. Paint the
// initial picture before calling AnimateFixed. The first focused frame starts
// the clock. Early frames retain the picture and buffer input for the next
// tick. Slow frames can run several updates before drawing. Returning false
// from update skips any remaining ticks and draw, then closes the window.
// Set [WindowOptions.MaxFPS] to limit window work independently of hz.
// A higher window rate allows more input samples between ticks.
//
// After losing focus or a gap longer than 250 ms, one immediate update
// reports [Input.Interrupted] instead of catching up. Held controls must
// return to neutral. As with [Canvas.Animate], call once from main.
func (c *Canvas) AnimateFixed(hz int, update func(Input) bool, draw func(), options WindowOptions) error {
	loop, err := animation.NewFixed(hz, wrapUpdate(update), draw)
	if err != nil {
		return err
	}
	return options.show(c, loop, &displayStarted, runWindow)
}
