package main

import (
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

// Start one scene earlier so every iteration includes a full repaint.
func BenchmarkSkyChange(b *testing.B) {
	for idx, name := range []string{"Sunset", "Moonlight", "Aurora", "Sunrise", "Glitch"} {
		b.Run(name, func(b *testing.B) {
			r := benchmarkRenderer()
			before := benchmarkGame(8)
			before.sceneOffset = (idx + len(landscapes) - 1) % len(landscapes)
			r.draw(&before)
			for b.Loop() {
				g := before
				g.frame(r, controls{cycleSky: true}, 0)
			}
		})
	}
}

// Measure synthesis without opening an audio device.
func BenchmarkChimePCM(b *testing.B) {
	for b.Loop() {
		unlockChime()
	}
}

// The audio worker generates the clips once, before consuming game events.
func BenchmarkSoundClips(b *testing.B) {
	for b.Loop() {
		soundClips()
	}
}

// Include a synchronous drain to keep the queue on its successful send path.
// The native audio replay measures playback with the actual worker.
func BenchmarkSoundQueue(b *testing.B) {
	for _, tc := range []struct {
		name   string
		events gameEvents
	}{
		{"Idle", gameEvents{}},
		{"Rotation", gameEvents{rotated: true}},
		{"Settle", gameEvents{settled: true}},
		{"DropAndClear", gameEvents{hardDropped: true, clearing: 4}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			q := make(soundQueue, 8)
			for b.Loop() {
				q.playEvents(tc.events)
				for range len(q) {
					<-q
				}
			}
		})
	}
}

func BenchmarkShortcut(b *testing.B) {
	var in graphics.Input
	for _, name := range []string{"Locked", "Unlocked"} {
		b.Run(name, func(b *testing.B) {
			s := skyShortcut{unlocked: name == "Unlocked"}
			for b.Loop() {
				s.cycle(in.KeyPressed, 0, true)
			}
		})
	}
}
