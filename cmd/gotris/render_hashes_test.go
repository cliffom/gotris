package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
)

var updateRenderHashes = flag.Bool("update-render-hashes", false, "replace the expected Gotris frame hashes")

// TestRenderHashes checks the same ordered RGB frames used to verify Turbo
// Graphics v0.1.1 and PR #220. Include idle steps to catch lost retained pixels.
func TestRenderHashes(t *testing.T) {
	const (
		path       = "testdata/render_hashes.txt"
		frameCount = 218
	)
	var want []string
	if !*updateRenderHashes {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		want = strings.Split(strings.TrimSuffix(text, "\n"), "\n")
		if len(want) != frameCount {
			t.Fatalf("%s has %d frames, want %d", path, len(want), frameCount)
		}
	}

	screen := benchmarkCanvas()
	rgb := make([]byte, width*height*3)
	var got []string
	record := func(scene string) {
		t.Helper()
		for y := range height {
			for x := range width {
				c := screen.GetPixel(x, y)
				i := (y*width + x) * 3
				rgb[i], rgb[i+1], rgb[i+2] = byte(c>>16), byte(c>>8), byte(c)
			}
		}
		frame := len(got)
		line := fmt.Sprintf("image %d %x", frame, sha256.Sum256(rgb))
		if frame < len(want) && line != want[frame] {
			t.Fatalf("frame %d (%s) differs from %s\n got %s\nwant %s", frame, scene, path, line, want[frame])
		}
		got = append(got, line)
	}
	renderHashFrames(t, screen, record)
	if len(got) != frameCount {
		t.Fatalf("rendered %d frames, want %d", len(got), frameCount)
	}
	if *updateRenderHashes {
		if err := os.WriteFile(path, []byte(strings.Join(got, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func renderHashFrames(t *testing.T, screen *graphics.Canvas, record func(string)) {
	var g game
	for i := range cycle {
		replay(screen, &g, i, false)
		record(fmt.Sprintf("replay step %d", i))
	}

	// Vary the stack, score, awards and previews across all seven pieces.
	spins := [...]spinType{noSpin, miniSpin, fullSpin}
	for i, kind := range allShapes {
		g = benchmarkGame(i * 2)
		g.active = kind.piece().shifted(3, hiddenRows+1)
		for j := range g.next {
			g.next[j] = allShapes[(i+j+1)%len(allShapes)]
		}
		g.held = kind
		g.score = 123456 + i*1_000_000
		g.lines = i * 20
		g.clearStreak = i
		g.backToBack = i%2 == 0
		g.holdUsed = !g.backToBack
		g.lastAward = award{lines: i % 4, points: 123 + i*10000, spin: spins[i%len(spins)], perfect: i == 3}
		draw(screen, &g)
		record(fmt.Sprintf("piece %d playing", kind))

		g.paused = true
		draw(screen, &g)
		record(fmt.Sprintf("piece %d paused", kind))

		g.paused, g.over = false, true
		draw(screen, &g)
		record(fmt.Sprintf("piece %d game over", kind))

		g = game{ready: true}
		for j := range g.next {
			g.next[j] = allShapes[(i+j)%len(allShapes)]
		}
		draw(screen, &g)
		record(fmt.Sprintf("piece %d ready", kind))
	}

	g = benchmarkGame(16)
	g.update(controls{rotate: clockwise, drop: true}, frameStep)
	if g.clearLeft != clearDuration {
		t.Fatal("expected the start of the four-row clear animation")
	}
	for elapsed := time.Duration(0); elapsed < clearDuration; elapsed += 5 * time.Millisecond {
		g.clearLeft = clearDuration - elapsed
		draw(screen, &g)
		record(fmt.Sprintf("four-row clear at %s", elapsed))
	}

	// Check the first level of each of the three later scenes.
	g = benchmarkGame(4)
	for _, lines := range []int{60, 90, 120} {
		g.lines = lines
		draw(screen, &g)
		record(fmt.Sprintf("scenery at level %d", g.level()))
	}

	g.frame(screen, controls{mute: true, help: true}, frameStep)
	record("muted controls and unmute prompt")

	g = benchmarkGame(8)
	g.active = shapeT.piece().shifted(3, hiddenRows+3)
	g.next = nextQueue{shapeS, shapeJ, shapeL, shapeI, shapeZ, shapeT}
	g.score, g.lines = 2580, 13
	draw(screen, &g)
	record("solid pieces and dashed ghost")
	g.frame(screen, controls{help: true}, frameStep)
	record("controls with sound on")
}
