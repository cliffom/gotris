package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"time"

	"github.com/ebitengine/oto/v3"
)

const sampleRate = 48000

type sound int

const (
	startSound sound = iota
	pauseSound
	resumeSound
	gameOverSound
	turnSound
	dropSound
	settleSound
	holdSound
	singleSound
	doubleSound
	tripleSound
	quadSound
	unlockSound
	soundCount
)

const stopSounds sound = -1

type soundQueue chan sound

func (q soundQueue) play(id sound) {
	select {
	case q <- id:
	default: // Don't stall gameplay if the audio device is unavailable or behind.
	}
}

// Discard pending effects so even a full queue can accept the stop request.
// The audio worker may consume a request while we drain the queue.
func (q soundQueue) stop() {
	for range len(q) {
		select {
		case <-q:
		default:
		}
	}
	q.play(stopSounds)
}

func (q soundQueue) playEvents(events gameEvents) {
	if events.restarted {
		q.stop()
		if events.started {
			q.play(startSound)
		}
		return
	}
	if events.gameOver {
		q.play(gameOverSound)
		return
	}
	if events.started {
		q.play(startSound)
	}
	if events.paused {
		q.play(pauseSound)
	}
	if events.resumed {
		q.play(resumeSound)
	}
	if events.rotated {
		q.play(turnSound)
	}
	if events.hardDropped {
		q.play(dropSound)
	}
	if events.settled {
		q.play(settleSound)
	}
	if events.held {
		q.play(holdSound)
	}
	if events.clearing > 0 {
		q.play(singleSound + sound(events.clearing-1))
	}
}

// One note per row, with a longer finish for the four-row clear.
func soundClips() [soundCount][]byte {
	return [...][]byte{
		startSound:    melody(80, 3, 392, 493.88, 587.33, 493.88, 783.99),
		pauseSound:    melody(90, 2, 659.25, 493.88),
		resumeSound:   melody(70, 2, 493.88, 659.25),
		gameOverSound: gameOverJingle(),
		turnSound:     sweep(42, 480, 920, 3600),
		dropSound:     sweep(125, 260, 55, 10500),
		settleSound:   sweep(72, 380, 135, 5700),
		holdSound:     melody(35, 2, 523.25, 261.63),
		singleSound:   melody(120, 1, 783.99),
		doubleSound:   melody(70, 2, 587.33, 987.77),
		tripleSound:   melody(65, 2, 523.25, 783.99, 1174.66),
		quadSound:     melody(60, 3, 392, 587.33, 987.77, 1567.98),
		unlockSound:   unlockChime(),
	}
}

// Descend through D minor, hang on the dominant, then land an octave lower.
func gameOverJingle() []byte {
	pcm := make([]byte, 0, 2*sampleRate*2)
	for _, chord := range []struct {
		ms                  int
		lead, harmony, bass float64
	}{
		{200, 587.33, 349.23, 146.83},
		{140, 440, 329.63, 130.81},
		{140, 349.23, 293.66, 116.54},
		{260, 277.18, 329.63, 110},
		{80, 0, 0, 0},
		{1000, 293.66, 174.61, 73.42},
	} {
		length := sampleRate * chord.ms / 1000
		for i := range length {
			t := float64(i) / sampleRate
			phase := 2 * math.Pi * t
			// Let the lead waver over a steady bass and its open fifth.
			lead := phase*chord.lead + 0.28*math.Sin(phase*5)
			wave := 0.85*math.Sin(lead) + 0.25*math.Sin(3*lead) +
				0.6*math.Sin(phase*chord.harmony) +
				math.Sin(phase*chord.bass) + 0.45*math.Sin(phase*chord.bass*3)
			envelope := min(1, t/0.003) * (1 - float64(i)/float64(length-1))
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(5600*wave*envelope)))
		}
	}
	return pcm
}

// A short upward chirp for a turn, or a falling pitch with a noisy impact.
func sweep(ms int, start, end, volume float64) []byte {
	length := sampleRate * ms / 1000
	pcm := make([]byte, 0, length*2)
	rng := rand.New(rand.NewPCG(3, 5))
	phase := 0.0
	for i := range length {
		left := 1 - float64(i)/float64(length-1)
		hz := end + (start-end)*left*left*left
		phase += 2 * math.Pi * hz / sampleRate
		wave := math.Sin(phase) + 0.25*math.Sin(3*phase)
		if start > end && i < sampleRate/80 {
			wave += 0.45 * (2*rng.Float64() - 1) * (1 - float64(i)/(sampleRate/80))
		}
		attack := min(1, float64(i)/(sampleRate*0.001))
		sample := int16(volume * wave * attack * left * left)
		pcm = binary.LittleEndian.AppendUint16(pcm, uint16(sample))
	}
	return pcm
}

func unlockChime() []byte {
	return melody(65, 4, 587.33, 739.99, 880, 1318.51, 1174.66)
}

func melody(beatMS, finalBeats int, notes ...float64) []byte {
	beat := sampleRate * beatMS / 1000
	pcm := make([]byte, 0, (len(notes)-1+finalBeats)*beat*2)
	for n, hz := range notes {
		length := beat
		if n == len(notes)-1 {
			length = finalBeats * beat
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

// Share one device and keep a reusable player for each effect. Different
// effects can overlap, while repeating the same action restarts its sound.
func (q soundQueue) run() {
	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate: sampleRate, ChannelCount: 1, Format: oto.FormatSignedInt16LE,
		// The macOS default queues 256 ms at 48 kHz mono.
		BufferSize: 20 * time.Millisecond,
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
	var players [soundCount]*oto.Player
	for id, pcm := range soundClips() {
		players[id] = ctx.NewPlayer(bytes.NewReader(pcm))
	}
	players[pauseSound].SetVolume(0.65)
	players[resumeSound].SetVolume(0.65)
	for id := range q {
		switch id {
		case stopSounds, gameOverSound:
			for _, p := range players {
				p.Pause()
			}
			if id == stopSounds {
				continue
			}
		case pauseSound:
			players[startSound].Pause()
			players[resumeSound].Pause()
		case resumeSound:
			players[pauseSound].Pause()
		}
		player := players[id]
		if _, err := player.Seek(0, io.SeekStart); err != nil {
			log.Print(err)
			continue
		}
		player.Play()
	}
}
