package main

import (
	"testing"
	"time"
)

func TestHeldKeyCadence(t *testing.T) {
	for _, tc := range []struct{ delay, interval time.Duration }{
		{horizontalDelay, horizontalRepeat},
		{softDropRepeat, softDropRepeat},
	} {
		k := repeatKey{wait: tc.delay}
		deadline := tc.delay
		for frame := 1; frame <= 120; frame++ {
			elapsed := time.Duration(frame) * frameStep
			want := elapsed >= deadline
			if got := k.repeat(frameStep, tc.interval); got != want {
				t.Fatalf("interval %v, frame %d at %v: repeat = %v, next deadline %v", tc.interval, frame, elapsed, got, deadline)
			}
			if want {
				deadline += tc.interval
			}
		}
	}
}

func TestHeldKeySkipsMissedRepeats(t *testing.T) {
	k := repeatKey{wait: time.Millisecond}
	if !k.repeat(3*horizontalRepeat, horizontalRepeat) || k.wait != time.Millisecond {
		t.Fatalf("expected one repeat and a 1 ms wait, got %v", k.wait)
	}
	if k.repeat(0, horizontalRepeat) {
		t.Fatal("a delayed frame caused an extra repeat")
	}
}
