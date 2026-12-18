package main

import (
	"testing"

	"github.com/cliffom/turbo-go/graphics"
)

// Start one scene earlier so every iteration includes a full repaint.
func BenchmarkSkyChange(b *testing.B) {
	for idx, name := range []string{"Sunset", "Moonlight", "Aurora", "Sunrise", "Glitch"} {
		b.Run(name, func(b *testing.B) {
			s := benchmarkCanvas()
			before := benchmarkGame(8)
			before.sceneOffset = (idx + len(landscapes) - 1) % len(landscapes)
			draw(s, &before)
			for b.Loop() {
				g := before
				g.frame(s, controls{cycleSky: true}, 0)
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

func BenchmarkShortcut(b *testing.B) {
	var in graphics.Input
	for _, name := range []string{"Locked", "Unlocked"} {
		b.Run(name, func(b *testing.B) {
			s := skyShortcut{unlocked: name == "Unlocked"}
			for b.Loop() {
				s.cycle(in.KeyPressed)
			}
		})
	}
}
