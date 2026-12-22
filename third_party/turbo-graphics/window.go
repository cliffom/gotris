package graphics

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/cliffom/turbo-graphics/internal/animation"
	"github.com/cliffom/turbo-graphics/internal/viewport"
)

// Ebitengine owns the main thread and supports only one run per process.
var displayStarted atomic.Bool

const defaultWindowTitle = "Turbo Graphics"

// Ebitengine v2.10.7 starts pacing skipped swaps at 60 Hz after four
// unmodified draws (internal/ui/context.go, drawGame). Repaint before
// then so SyncWithFPS keeps sampling input even on an idle canvas.
const maxSkippedDraws = 3

// WindowOptions configures one display attempt. Its zero value matches
// [Canvas.Show] and [Canvas.Animate].
type WindowOptions struct {
	// Title sets the window title. An empty title uses "Turbo Graphics".
	Title string
	// IntegerScale centers the canvas at the largest whole-number scale
	// that fits the window, with black margins. Below 1× the entire image
	// shrinks proportionally. Drawing and input stay in canvas pixels.
	IntegerScale bool
	// InitialScale requests this many window points per canvas pixel at
	// launch. Zero means 1×. Negative values return an error. The window
	// shrinks to fit 80% of the display, in whole steps when IntegerScale
	// is set and at least 1× fits. Resizing ignores InitialScale.
	InitialScale int
	// MaxFPS limits window frames and input samples per second. Zero
	// leaves pacing to the backend. Use 5–1000 to opt in. This does not
	// change VSync or the simulation rate of [Canvas.AnimateFixed].
	MaxFPS int
	// CloseHandler intercepts Escape and desktop close requests during
	// animation. Return false from the update callback to actually quit.
	// A request can arrive between fixed updates.
	CloseHandler interface{ RequestClose() }
}

// Show displays the finished canvas until Esc or window close. Call it once
// from main, even if startup fails. Do not draw while Show is running.
func (c *Canvas) Show() error {
	return c.ShowWithOptions(WindowOptions{})
}

// ShowWithOptions works like [Canvas.Show] with the given window settings.
func (c *Canvas) ShowWithOptions(options WindowOptions) error {
	return options.show(c, animation.Loop{}, &displayStarted, runWindow)
}

// Animate calls next once per focused display frame. The rate depends on
// the display and the work in next. Missed frames are never replayed.
// Draw only inside next while Animate runs. Return true to present the
// completed picture and continue. Pixels persist until overwritten or
// cleared with Clear or ClearTransparent. Return false to exit without
// presenting another frame.
//
// Losing focus pauses callbacks. On return, previously held controls report
// a release. Release held buttons and recenter deflected sticks to use them
// again. Escape, window close and returning false end normally. Call one
// display method once from main. All report display errors.
func (c *Canvas) Animate(next func(Input) bool) error {
	return c.AnimateWithOptions(next, WindowOptions{})
}

// AnimateWithOptions works like [Canvas.Animate] with the given window settings.
func (c *Canvas) AnimateWithOptions(next func(Input) bool, options WindowOptions) error {
	if next == nil {
		return errors.New("graphics: Animate needs a frame callback")
	}
	return options.show(c, animation.Loop{Update: wrapUpdate(next)}, &displayStarted, runWindow)
}

func (options WindowOptions) show(c *Canvas, loop animation.Loop, started *atomic.Bool, run func(*window) error) error {
	if c.Size() == (image.Point{}) {
		return errors.New("graphics: create a canvas with New before displaying it")
	}
	if c.view {
		return errors.New("graphics: display the original canvas instead of a view")
	}
	if options.InitialScale < 0 {
		return errors.New("graphics: InitialScale cannot be negative")
	}
	if options.MaxFPS != 0 && (options.MaxFPS < animation.MinFPS || options.MaxFPS > animation.MaxFPS) {
		return fmt.Errorf("graphics: MaxFPS must be zero or between %d and %d", animation.MinFPS, animation.MaxFPS)
	}
	if started.Swap(true) {
		return errors.New("graphics: display only once per program")
	}
	if options.Title == "" {
		options.Title = defaultWindowTitle
	}
	if err := run(&window{canvas: *c, loop: loop, options: options}); err != nil {
		return fmt.Errorf("graphics: show window: %w", err)
	}
	return nil
}

type window struct {
	options WindowOptions
	view    viewport.View
	canvas  Canvas
	frame   *ebiten.Image
	target  *ebiten.Image
	skipped int
	loop    animation.Loop
	pacer   animation.Pacer
	pad     gamepadReader
}

func runWindow(w *window) error {
	monitor := ebiten.Monitor()
	if monitor == nil {
		return errors.New("no monitor available")
	}
	width, height := monitor.Size()
	size := w.initialSize(width, height)
	ebiten.SetWindowTitle(w.options.Title)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSize(size.X, size.Y)
	if w.options.CloseHandler != nil && w.loop.Update != nil {
		ebiten.SetWindowClosingHandled(true)
	}
	// Sample focus even in the background. Sync avoids catch-up updates
	// after slow frames, debugger stops and focus changes.
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	return ebiten.RunGame(w)
}

func (w *window) initialSize(width, height int) image.Point {
	return viewport.InitialSize(w.canvas.Size(), image.Pt(width, height), w.options.InitialScale, w.options.IntegerScale)
}

func (w *window) Layout(width, height int) (int, int) {
	view := viewport.Layout(w.canvas.Size(), image.Pt(width, height), w.options.IntegerScale)
	if view != w.view {
		w.target = nil
		w.view = view
	}
	return w.view.Size.X, w.view.Size.Y
}

func (w *window) Update() error {
	if err := w.poll(); err != nil {
		return err
	}
	// Keep the backend's normal clear on frames with new pixels. On idle
	// frames retain the previous target so Draw can skip the submission.
	ebiten.SetScreenClearedEveryFrame(w.canvas.state.dirty)
	return nil
}

func (w *window) poll() error {
	focused := ebiten.IsFocused()
	var raw animation.Sample
	if focused {
		raw = readControls(w.loop.Update == nil)
		if w.loop.Update != nil {
			raw.Pad = w.pad.read(w.loop.Connected())
			// A controller may have reconnected while updates were paused.
			if raw.Pad.Connected && (!w.loop.Connected() || w.loop.Paused()) {
				configureBackButtons()
			}
		}
	}
	if w.options.CloseHandler != nil && w.loop.Update != nil {
		command := runtime.GOOS == "darwin" && raw.Down&keyBit(KeyW) != 0 && ebiten.IsKeyPressed(ebiten.KeyMeta)
		w.handleClose(&raw, ebiten.IsWindowBeingClosed(), command)
	}
	return w.advance(w.frameTime(focused, time.Now, time.Sleep), focused, raw)
}

func (w *window) handleClose(raw *animation.Sample, closing, command bool) {
	shortcuts := keyBit(keyEscape)
	if command {
		shortcuts |= keyBit(KeyW)
	}
	if closing || !w.loop.Paused() && raw.Pressed&shortcuts != 0 {
		w.options.CloseHandler.RequestClose()
	}
	// The default loop treats even a held Escape as immediate termination.
	raw.Down &^= shortcuts
	raw.Pressed &^= shortcuts
}

func (w *window) frameTime(focused bool, clock func() time.Time, sleep func(time.Duration)) time.Time {
	if w.options.MaxFPS != 0 {
		return w.pacer.Wait(w.options.MaxFPS, focused && w.loop.Paused(), clock, sleep)
	}
	if w.loop.Fixed() && focused {
		return clock()
	}
	return time.Time{}
}

func (w *window) advance(now time.Time, focused bool, raw animation.Sample) error {
	if focused && w.loop.Paused() {
		w.target = nil
	}
	raw.X, raw.Y = w.view.CanvasPoint(raw.X, raw.Y)
	if !w.loop.Frame(now, focused, raw, w.canvas.Size()) {
		return ebiten.Termination
	}
	return nil
}

func (w *window) Draw(screen *ebiten.Image) {
	cleared := ebiten.IsScreenClearedEveryFrame()
	if w.skipDraw(screen, cleared) {
		return
	}
	if !cleared {
		screen.Clear()
	}
	w.target = screen
	w.submit(screen)
}

func (w *window) submit(screen *ebiten.Image) {
	w.syncFrame(ebiten.NewImageFromImage, (*ebiten.Image).WritePixels)
	var op ebiten.DrawImageOptions
	if v := w.view; v.Scale != viewport.FitScale {
		op.GeoM.Scale(float64(v.Scale), float64(v.Scale))
		op.GeoM.Translate(float64(v.Offset.X), float64(v.Offset.Y))
	}
	screen.DrawImage(w.frame, &op)
}

func (w *window) skipDraw(screen *ebiten.Image, cleared bool) bool {
	if !cleared && w.frame != nil && !w.canvas.state.dirty && w.target == screen && w.skipped < maxSkippedDraws {
		w.skipped++
		return true
	}
	w.skipped = 0
	return false
}

// Update and Draw are serialized. Keep pending writes across updates until
// the retained texture has consumed the latest pixels.
func (w *window) syncFrame(create func(image.Image) *ebiten.Image, upload func(*ebiten.Image, []byte)) {
	if w.frame == nil {
		w.frame = create(w.canvas.pixels)
	} else if w.canvas.state.dirty {
		upload(w.frame, w.canvas.pixels.Pix)
	} else {
		return
	}
	w.canvas.state.dirty = false
}
