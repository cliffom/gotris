package animation

import (
	"errors"
	"fmt"
	"time"
)

const (
	// MaxUpdateRate and maxFrameGap bound each batch to 60 updates.
	MaxUpdateRate = 240
	maxFrameGap   = 250 * time.Millisecond
)

// NewFixed validates the callbacks and prepares an unprimed fixed-rate loop.
func NewFixed(hz int, update func(Input) bool, draw func()) (Loop, error) {
	if hz < 1 || hz > MaxUpdateRate {
		return Loop{}, fmt.Errorf("graphics: AnimateFixed needs a rate from 1 to %d Hz", MaxUpdateRate)
	}
	if update == nil || draw == nil {
		return Loop{}, errors.New("graphics: AnimateFixed needs update and draw callbacks")
	}
	return Loop{Update: update, fixed: fixedAnimation{hz: int64(hz), draw: draw}}, nil
}

// Reset primes a fixed loop with a neutral focused sample at start.
func (l *Loop) Reset(start time.Time) {
	l.fixed = fixedAnimation{hz: l.fixed.hz, draw: l.fixed.draw, last: start, started: true}
	l.input = inputState{sampled: true}
	l.stopped = false
}

type fixedAnimation struct {
	hz      int64
	draw    func()
	last    time.Time
	credit  int64
	pending Input
	held    Controls
	padHeld Buttons
	started bool // A supplied timestamp can be the zero time.
}

func (a *fixedAnimation) steps(now time.Time, resumed bool) (int, bool) {
	last := a.last
	a.last = now
	if !a.started {
		a.started = true
		return 0, false
	}
	elapsed := now.Sub(last)
	if resumed || elapsed > maxFrameGap {
		a.credit = 0
		return 1, true
	}

	// Measure fractional ticks in nanoseconds × Hz so we never round
	// the tick period. Accept a timestamp up to 1 ns early but subtract
	// the full tick, carrying even a small negative balance forward.
	const tick = int64(time.Second)
	a.credit += int64(elapsed) * a.hz
	n := (a.credit + a.hz) / tick
	a.credit -= n * tick
	return int(n), false
}

func (a *fixedAnimation) advance(n int, in Input, update func(Input) bool) bool {
	// Use the latest positions and held state. Coalesce observed edges
	// until the first tick, including a disconnect followed by reconnect.
	in.pad.disconnected = in.pad.disconnected || a.pending.pad.disconnected
	if in.interrupted {
		// Release only controls the simulation saw held. A tap abandoned
		// before its first tick must not produce a stray release.
		in.released, in.pad.released = a.held, a.padHeld
	} else {
		in.pressed |= a.pending.pressed
		in.released |= a.pending.released
		in.pad.pressed |= a.pending.pad.pressed
		in.pad.released |= a.pending.pad.released
	}
	if n == 0 {
		a.pending = in
		return true
	}
	a.pending = Input{}
	a.held, a.padHeld = in.down, in.pad.sample.Down
	for range n {
		if !update(in) {
			return false
		}
		in.pressed, in.released = 0, 0
		in.pad.pressed, in.pad.released = 0, 0
		in.interrupted, in.pad.disconnected = false, false
	}
	a.draw()
	return true
}
