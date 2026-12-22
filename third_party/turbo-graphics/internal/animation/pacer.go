package animation

import "time"

const (
	// MinFPS keeps even the longest planned wait below maxFrameGap.
	MinFPS = int(time.Second/maxFrameGap) + 1
	// MaxFPS allows window intervals down to one millisecond.
	MaxFPS = 1000
)

// Pacer schedules native frames independently of simulation ticks.
type Pacer struct {
	origin, last time.Time
	started      bool
}

// Wait sleeps only for the part of the frame left after rendering and
// VSync. Return real elapsed time to the simulation, including oversleep.
func (p *Pacer) Wait(fps int, resumed bool, clock func() time.Time, sleep func(time.Duration)) time.Time {
	now := clock()
	if p.started && !resumed {
		// Pick the first deadline after the previous frame, skipping any
		// missed slots. Each second repeats the same fractional pattern.
		// Round up so a 60 FPS window never wakes just shy of a 60 Hz tick.
		rate := time.Duration(fps)
		phase := p.last.Sub(p.origin) % time.Second
		slot := phase*rate/time.Second + 1
		offset := (slot*time.Second + rate - 1) / rate
		if left := p.last.Add(offset - phase).Sub(now); left > 0 {
			sleep(left)
			now = clock()
		}
	}
	if !p.started || resumed || now.Sub(p.last) > maxFrameGap {
		p.origin = now
		p.started = true
	}
	p.last = now
	return now
}
