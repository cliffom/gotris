package main

import (
	"bytes"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func TestFixedTickTimers(t *testing.T) {
	// Timers can start at any phase of the fractional tick.
	for phase := range updateHz {
		loop := gameLoop{g: gameWithT(), tick: phase}
		start := loop.g.active
		for range updateHz {
			loop.update(graphics.Input{})
		}
		if loop.g.active != start.shifted(0, 1) || loop.g.fall != 0 {
			t.Fatalf("phase %d: level one should fall one row in 60 ticks", phase)
		}
		loop.g.active = loop.g.landing()
		for range updateHz/2 - 1 {
			loop.update(graphics.Input{})
		}
		if loop.g.board != [rows]row{} {
			t.Fatal("locked before 500 ms")
		}
		loop.update(graphics.Input{})
		if loop.g.board == [rows]row{} {
			t.Fatalf("phase %d: did not lock at 500 ms", phase)
		}
	}
}

func TestFixedWindowInput(t *testing.T) {
	g := benchmarkGame(0)
	loop := gameLoop{g: g, drawn: g, renderer: benchmarkRenderer(), sounds: make(soundQueue, 8)}
	defer loop.display.update(false)
	loop.renderer.draw(&g)
	driver, err := graphicstest.NewFixed(loop.renderer.screen, updateHz, loop.update, loop.draw)
	if err != nil {
		t.Fatal(err)
	}
	frame := func(n int, sample graphicstest.Sample) {
		t.Helper()
		if !driver.Frame(time.Unix(0, int64(n)*int64(time.Second)/maxFPS), sample) {
			t.Fatal("unexpected exit")
		}
	}
	idle := graphicstest.Sample{Connected: true}
	frame(0, idle)
	frame(1, graphicstest.Sample{Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonDPadLeft}})
	if loop.g != g {
		t.Fatal("early input changed the game before a tick")
	}
	frame(2, idle)
	if loop.g.active != g.active.shifted(-1, 0) || !loop.input.usingPad {
		t.Fatal("released D-pad tap did not count as controller play")
	}
	// A disconnect and reconnect can be coalesced into one tick.
	frame(3, graphicstest.Sample{})
	frame(4, idle)
	if !loop.g.paused || loop.input.usingPad || len(loop.sounds) != 1 || <-loop.sounds != pauseSound {
		t.Fatal("lost controller should pause exactly once even after reconnect")
	}
	frame(5, graphicstest.Sample{Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonStart}})
	frame(6, idle)
	if loop.g.paused || len(loop.sounds) != 1 || <-loop.sounds != resumeSound {
		t.Fatal("Start should resume once")
	}
	// A buffered turn followed by three ticks needs one sound and one
	// final picture including the turn on the first tick.
	frame(7, graphicstest.Sample{Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonSouth}})
	frame(12, idle)
	if len(loop.sounds) != 1 || <-loop.sounds != turnSound || loop.g.fall != 4*time.Second/updateHz {
		t.Fatalf("unexpected catch-up events or gravity: %v", loop.g.fall)
	}
	want := benchmarkRenderer()
	want.draw(&loop.g)
	a, b := make([]byte, width*height*4), make([]byte, width*height*4)
	loop.renderer.screen.ReadPixels(a)
	want.screen.ReadPixels(b)
	if !bytes.Equal(a, b) {
		t.Fatal("batched draw differs from a full repaint")
	}
	before := loop.g
	before.paused = true
	frame(13, graphicstest.Sample{Unfocused: true})
	frame(60, idle)
	if loop.g != before || len(loop.sounds) != 1 || <-loop.sounds != pauseSound {
		t.Fatal("returning to focus should pause without advancing the game")
	}
	frame(62, graphicstest.Sample{Keys: []graphics.Key{graphics.KeyP}})
	if loop.g.paused || len(loop.sounds) != 1 || <-loop.sounds != resumeSound {
		t.Fatal("keyboard resume failed")
	}
	frame(100, graphicstest.Sample{})
	if loop.g != before || len(loop.sounds) != 1 || <-loop.sounds != pauseSound {
		t.Fatal("a stall over 250 ms should pause instead of catching up")
	}
}
