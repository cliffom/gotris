package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

var demoDir = flag.String("demo-dir", "", "write the README replay and audio for make demo")

// Start mid-game, four rows short of the switch to moonlight. Feed the bag
// one piece at a time so the preview queue and the final Hold stay repeatable.
func TestGameplayDemo(t *testing.T) {
	const T, S, O, J, I, Z, L = shapeT, shapeS, shapeO, shapeJ, shapeI, shapeZ, shapeL
	g := game{
		score: 12300, lines: 26, held: I,
		next: nextQueue{T, Z, L, I, L, O},
		board: [rows]row{
			rows - 8: {I, I, I, I},
			{L, O, O, J},
			{L, O, O, J, 0, 0, 0, T},
			{L, L, J, J, 0, 0, T, T, T},
			{O, O, I, S, Z, Z, J, J, J},
			{O, O, I, S, S, Z, Z, S, J},
			{O, O, I, J, S, Z, Z, S, S},
			{O, O, I, J, J, J, Z, Z, S},
		},
	}
	g.enter(S)
	g.move(0, 4)
	pieces := []shape{T, S, J, Z, T, O, L, I, J, S, Z, T, O, J, L, S, I}

	// Normal tests exercise the replay without running FFmpeg or writing files.
	var capture func(*game, gameEvents)
	if *demoDir != "" {
		capture = demoRecorder(t, *demoDir)
	}
	for tick, input := range demoInputs() {
		if g.bag.remaining == 0 {
			if len(pieces) == 0 {
				t.Fatalf("ran out of pieces at tick %d", tick)
			}
			g.bag.order[0], g.bag.remaining = pieces[0], 1
			pieces = pieces[1:]
		}
		events := g.update(input, frameStep)
		if capture != nil {
			capture(&g, events)
		}
	}
	if g.over || g.lines != 38 || !g.lastAward.perfect || g.lastAward.lines != 4 || g.scenery() != moonlight {
		t.Fatalf("expected a four-row perfect clear at level 4, got %d rows, award %+v", g.lines, g.lastAward)
	}
}

// Recorded control presses by zero-based tick. Several actions can share a tick.
func demoInputs() (inputs [781]controls) {
	for _, tick := range []int{245, 251, 287, 293, 299, 305, 364, 395, 516, 522, 528, 534} {
		inputs[tick].dx = -1
	}
	for _, tick := range []int{
		11, 97, 103, 132, 138, 144, 150, 178, 184, 190, 196, 327, 333, 339, 438, 473,
		479, 485, 491, 558, 564, 599, 605, 611, 617, 675, 681, 687, 693,
	} {
		inputs[tick].dx = 1
	}
	for _, tick := range []int{55, 177, 244, 363, 394, 406, 437, 557, 569, 598, 674} {
		inputs[tick].rotate = clockwise
	}
	for _, tick := range []int{131, 472} {
		inputs[tick].rotate = counterclockwise
	}
	for _, tick := range []int{
		3, 7, 10, 14, 18, 22, 26, 30, 34, 37, 41, 48, 52, 56, 60, 64,
		68, 71, 75, 79, 83, 89, 93, 97, 101, 105, 109, 112, 116, 124, 128, 132,
		136, 140, 144, 147, 151, 155, 159, 163, 170, 174, 178, 182, 186, 190, 193, 197,
		201, 205, 209, 236, 239, 241, 244, 246, 249, 252, 254, 257, 259, 262, 264, 267,
		270, 278, 281, 283, 286, 288, 291, 294, 296, 299, 301, 304, 306, 309, 312, 314,
		318, 321, 323, 326, 328, 331, 334, 336, 339, 341, 344, 346, 349, 355, 358, 360,
		363, 365, 368, 371, 373, 376, 378, 381, 386, 389, 391, 394, 396, 399, 402, 404,
		407, 409, 412, 414, 429, 432, 434, 437, 439, 442, 445, 447, 450, 452, 455, 457,
		460, 464, 467, 469, 472, 474, 477, 480, 482, 485, 487, 490, 492, 495, 507, 510,
		512, 515, 517, 520, 523, 525, 528, 530, 533, 536, 539, 549, 552, 554, 557, 559,
		562, 565, 567, 570, 572, 575, 577, 590, 593, 595, 598, 600, 603, 606, 608, 611,
		619, 622, 624, 627, 651, 654, 656, 659, 661, 666, 669, 671, 674, 676, 679, 682,
		684, 687, 689, 692, 694, 697, 700, 702, 726, 729, 731, 734, 736, 739, 742, 744,
		747, 749, 752, 754, 757, 760, 762, 765, 767, 770, 772,
	} {
		inputs[tick].down = true
	}
	for _, tick := range []int{44, 85, 120, 166, 213, 275, 315, 352, 383, 426, 461, 504, 546, 587, 628, 703} {
		inputs[tick].drop = true
	}
	inputs[663].hold = true
	return inputs
}

// Stream the canvas to FFmpeg so both formats share a lossless recording
// without writing over a gigabyte of raw frames to disk.
func demoRecorder(t *testing.T, dir string) func(*game, gameEvents) {
	screen, err := graphics.New(width, height)
	if err != nil {
		t.Fatal(err)
	}
	r := newRenderer(screen)
	cmd := exec.Command("ffmpeg", "-v", "error", "-f", "rawvideo", "-pixel_format", "rgba",
		"-video_size", fmt.Sprintf("%dx%d", width, height), "-framerate", fmt.Sprint(updateHz),
		"-i", "-", "-c:v", "libx264rgb", "-preset", "ultrafast", "-crf", "0", filepath.Join(dir, "frames.mkv"))
	cmd.Stderr = os.Stderr
	video, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var audio []byte
	t.Cleanup(func() {
		video.Close()
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
		encode := exec.Command("ffmpeg", "-v", "error", "-f", "s16le", "-ar", fmt.Sprint(sampleRate),
			"-ac", "1", "-i", "-", "-c:a", "aac", "-b:a", "128k", filepath.Join(dir, "audio.m4a"))
		encode.Stdin = bytes.NewReader(audio)
		encode.Stderr = os.Stderr
		if err := encode.Run(); err != nil {
			t.Fatal(err)
		}
	})

	pixels := make([]byte, width*height*4)
	clips := soundClips()
	queue := make(soundQueue, soundCount)
	var playing [soundCount][]byte
	return func(g *game, events gameEvents) {
		r.draw(g)
		screen.ReadPixels(pixels)
		if _, err := video.Write(pixels); err != nil {
			t.Fatal(err)
		}

		// As in soundQueue.run, different clips overlap and repeats restart.
		queue.playEvents(events)
		for len(queue) > 0 {
			id := <-queue
			if id == stopSounds {
				playing = [soundCount][]byte{}
				continue
			}
			playing[id] = clips[id]
		}
		for range sampleRate / updateHz {
			sum := 0
			for id, pcm := range playing {
				if len(pcm) > 0 {
					sum += int(int16(binary.LittleEndian.Uint16(pcm)))
					playing[id] = pcm[2:]
				}
			}
			audio = binary.LittleEndian.AppendUint16(audio, uint16(max(-32768, min(32767, sum))))
		}
	}
}
