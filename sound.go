package main

import (
	"bytes"
	"encoding/binary"
	"log"
	"math"
	"time"

	"github.com/ebitengine/oto/v3"
)

const sampleRate = 48000

// A quick rising arpeggio with a longer ringing note at the end.
func unlockChime() []byte {
	const beat = sampleRate * 65 / 1000
	notes := [...]float64{587.33, 739.99, 880, 1318.51, 1174.66} // D5 F#5 A5 E6 D6
	pcm := make([]byte, 0, (len(notes)+3)*beat*2)
	for n, hz := range notes {
		length := beat
		if n == len(notes)-1 {
			length = 4 * beat
		}
		for i := range length {
			// A few odd harmonics give the pulse a softer arcade sound.
			phase := 2 * math.Pi * hz * float64(i) / sampleRate
			wave := math.Sin(phase) + math.Sin(3*phase)/3 + math.Sin(5*phase)/5
			attack := min(1, float64(i)/(sampleRate*0.002))
			decay := 1 - float64(i)/float64(length-1)
			sample := int16(9000 * wave * attack * decay)
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(sample))
		}
	}
	return pcm
}

// Called once per session, off the game loop so device setup can't stall play.
func playUnlockChime() {
	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate: sampleRate, ChannelCount: 1, Format: oto.FormatSignedInt16LE,
	})
	if err != nil {
		log.Print(err)
		return
	}
	<-ready
	if err := ctx.Err(); err != nil {
		log.Print(err)
		return
	}
	player := ctx.NewPlayer(bytes.NewReader(unlockChime()))
	player.Play()
	// Oto stops playback if the player becomes unreachable.
	for player.IsPlaying() {
		time.Sleep(20 * time.Millisecond)
	}
	if err := player.Err(); err != nil {
		log.Print(err)
	}
}
