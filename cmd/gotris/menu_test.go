package main

import (
	"bytes"
	"image"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func testArcade(t *testing.T, mode gameMode) (*arcade, func(graphicstest.Sample)) {
	t.Helper()
	screen := newSpriteCanvas(versusWidth, versusHeight)
	app := newArcade(screen, make(soundQueue, 32), mode)
	t.Cleanup(func() {
		app.solo.display.update(false)
		app.versus.display.update(false)
	})
	app.draw()
	driver, err := graphicstest.NewFixed(screen, updateHz, app.update, app.draw)
	if err != nil {
		t.Fatal(err)
	}
	tick := 0
	frame := func(sample graphicstest.Sample) {
		t.Helper()
		if !driver.Frame(time.Unix(0, int64(tick)*int64(time.Second)/updateHz), sample) {
			t.Fatal("unexpected exit")
		}
		tick++
	}
	return app, frame
}

func snapshot(s *graphics.Canvas) []byte {
	pixels := make([]byte, s.Size().X*s.Size().Y*4)
	s.ReadPixels(pixels)
	return pixels
}

func TestControllerPrompts(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mode   gameMode
		player int
	}{{"Solo", soloMode, 1}, {"PvP", pvpMode, 2}, {"CPU", cpuMode, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			app, frame := testArcade(t, tc.mode)
			unplugged, plugged := graphicstest.Sample{}, graphicstest.Sample{Connected: true}
			frame(unplugged)
			menu := snapshot(app.title.screen)
			frame(plugged)
			if app.menu.padPlayer() != tc.player || bytes.Equal(menu, snapshot(app.title.screen)) {
				t.Fatal("connecting without a button press should show the controller assignment")
			}
			frame(unplugged)
			if !bytes.Equal(menu, snapshot(app.title.screen)) || len(app.solo.sounds) != 0 || app.motion.selectedAt != 0 {
				t.Fatal("disconnecting should silently restore the keyboard menu")
			}

			frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeyEnter}})
			press := menuPress(frame, false)
			press(graphics.KeyP, graphics.ButtonStart)
			press(graphics.KeyDown, graphics.ButtonDPadDown)
			press(graphics.KeyDown, graphics.ButtonDPadDown)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			help := app.solo.renderer.helpOverlay
			if tc.mode != soloMode {
				help = app.versus.renderer.sides[tc.player-1].helpOverlay
			}
			keyboard := snapshot(app.title.screen)
			frame(plugged)
			want := newSpriteCanvas(help.Size().X, help.Size().Y)
			want.Clear(night) // The field shows through at the panel corners.
			drawPadHelp(want, tc.player)
			if !bytes.Equal(snapshot(help), snapshot(want)) {
				t.Fatalf("wrong controller Help for P%d", tc.player)
			}
			frame(unplugged)
			if !bytes.Equal(keyboard, snapshot(app.title.screen)) {
				t.Fatal("disconnecting did not restore the complete keyboard Help screen")
			}
		})
	}
}

func TestModeSelection(t *testing.T) {
	app, frame := testArcade(t, soloMode)
	key := func(k graphics.Key) {
		frame(graphicstest.Sample{})
		frame(graphicstest.Sample{Keys: []graphics.Key{k}})
	}
	button := func(b graphics.GamepadButton) {
		frame(graphicstest.Sample{Connected: true})
		frame(graphicstest.Sample{Connected: true, Buttons: []graphics.GamepadButton{b}})
	}
	returnToMenu := func() {
		key(graphics.KeyR)
		key(graphics.KeyDown)
		key(graphics.KeyEnter)
	}
	title := snapshot(app.title.screen)
	key(graphics.KeyEnter)
	if !app.playing || app.solo.g.ready || app.solo.g.active.kind == empty {
		t.Fatal("one Enter should start solo play")
	}
	returnToMenu()
	if app.playing || !bytes.Equal(title, snapshot(app.title.screen)) {
		t.Fatal("reset did not restore the intro screen")
	}
	key(graphics.KeyRight)
	pair := app.title.portraits[1:3]
	if pair[0].drawn.dy == 0 || pair[1].drawn.dy != 0 {
		t.Fatal("the blue PvP gopher should start its hop first")
	}
	for range 8 {
		frame(graphicstest.Sample{})
	}
	if pair[0].drawn.dy >= 0 || pair[1].drawn.dy >= 0 {
		t.Fatal("both PvP gophers should be airborne")
	}
	key(graphics.KeyEnter)
	if !app.playing || app.versus.m.cpu != noCPU || app.versus.m.players[0] != app.versus.m.players[1] {
		t.Fatal("PvP should start with identical deals")
	}
	returnToMenu()
	if app.motion != (menuMotion{}) {
		t.Fatal("reset carried the previous hop into the menu")
	}
	key(graphics.KeyD)
	if app.menu.mode != cpuMode || app.menu.level != medium {
		t.Fatal("CPU should default to Medium")
	}
	selectedAt := app.motion.selectedAt
	key(graphics.KeyDown)
	key(graphics.KeyDown)
	key(graphics.KeyO)
	key(graphics.KeyEnter)
	key(graphics.KeyBackspace)
	if app.motion.selectedAt != selectedAt {
		t.Fatal("changing difficulty or mute restarted the hop")
	}
	key(graphics.KeyEnter)
	m := &app.versus.m
	if !app.playing || m.cpu != easy || !m.players[0].muted || m.players[0].active.kind == m.players[1].active.kind {
		t.Fatal("Easy should start with different pieces and respect mute")
	}
	key(graphics.KeyUp)
	if m.cpu != easy || app.menu.level != easy {
		t.Fatal("difficulty changed during play")
	}
	returnToMenu()
	if app.playing || app.menu != (menu{mode: cpuMode, level: easy, muted: true}) {
		t.Fatal("reset lost the selected mode, difficulty or mute setting")
	}
	button(graphics.ButtonDPadUp)
	button(graphics.ButtonDPadUp)
	button(graphics.ButtonDPadUp)
	button(graphics.ButtonDPadRight)
	button(graphics.ButtonDPadLeft)
	button(graphics.ButtonSouth)
	if !app.playing || m.cpu != hard || m.players[0].active.facing != 0 || !app.versus.input[0].usingPad {
		t.Fatal("controller confirmation should start Hard without rotating the piece")
	}
	button(graphics.ButtonNorth)
	button(graphics.ButtonDPadDown)
	button(graphics.ButtonSouth)
	button(graphics.ButtonDPadRight)
	button(graphics.ButtonStart)
	if !app.playing || app.menu.mode != soloMode || !app.solo.g.muted || !app.solo.input.usingPad {
		t.Fatal("controller should be able to return to Solo")
	}
}

func TestMenuCardAlignment(t *testing.T) {
	r := newMenuRenderer(newSpriteCanvas(versusWidth, versusHeight))
	for _, level := range []difficulty{easy, medium, hard} {
		r.draw(menu{mode: cpuMode, level: level}, menuMotion{}, true)
		for mode, card := range r.options {
			// Measure the three visible rows independently of the layout
			// calculation, excluding the stepped frame and its background.
			size := card.Size()
			var rows []image.Rectangle
			for y := 12; y < size.Y-12; y++ {
				for x := 12; x < size.X-12; x++ {
					if c := card.GetPixel(x, y); c == night || c == selectedFill {
						continue
					}
					if len(rows) == 0 || rows[len(rows)-1].Max.Y < y {
						rows = append(rows, image.Rectangle{})
					}
					i := len(rows) - 1
					rows[i] = rows[i].Union(image.Rect(x, y, x+1, y+1))
				}
			}
			if len(rows) != 3 || rows[0].Min.Y != size.Y-rows[2].Max.Y ||
				rows[1].Min.Y-rows[0].Max.Y != rows[2].Min.Y-rows[1].Max.Y {
				t.Fatalf("mode %d has unbalanced vertical spacing: %v", mode, rows)
			}
			for _, row := range rows {
				// A leading 1 has a one-pixel bearing at the center of the text.
				if dx := row.Min.X + row.Max.X - size.X; dx < -2 || dx > 2 {
					t.Fatalf("mode %d has an off-center row: %v", mode, row)
				}
			}
		}
	}
}

func TestMenuPortraits(t *testing.T) {
	screen := newSpriteCanvas(versusWidth, versusHeight)
	sounds := make(soundQueue, 16)
	app := newArcade(screen, sounds, soloMode)
	app.draw()
	// Mark the sky and a label. Neither should be repainted by animation.
	screen.Pixel(0, 0, gold)
	card := app.title.options[soloMode]
	_, nameY, _ := cardRows(card)
	card.Pixel(card.Size().X/2, nameY, 0x010203)
	for i, p := range app.title.portraits {
		open := snapshot(p.area)
		// Batch ticks between draws to exercise retained-frame comparisons.
		at := func(tick int) []byte {
			for app.motion.tick < tick {
				app.update(graphics.Input{})
			}
			app.draw()
			return snapshot(p.area)
		}
		half := at(p.firstBlink)
		closed := at(p.firstBlink + 3)
		if bytes.Equal(open, half) || bytes.Equal(half, closed) || bytes.Equal(open, closed) {
			t.Fatalf("portrait %d missing a blink frame", i)
		}
		if !bytes.Equal(open, at(p.firstBlink+8)) {
			t.Fatalf("portrait %d did not reopen cleanly", i)
		}
	}
	if screen.GetPixel(0, 0) != gold || card.GetPixel(card.Size().X/2, nameY) != 0x010203 || len(sounds) != 0 {
		t.Fatal("idle blinks repainted the menu or played a selection sound")
	}
}

func TestComputerDeal(t *testing.T) {
	for level := easy; level <= hard; level++ {
		m := newMatch(level)
		a, b := m.players[0], m.players[1]
		if a.next[0] == b.next[0] || a.bag.rng == b.bag.rng {
			t.Fatal("the CPU needs its own opening shape and shuffle stream")
		}
		// The independently shuffled opening must still be a seven-bag.
		for range 3 {
			seen := [len(allShapes) + 1]bool{}
			for range allShapes {
				b.spawn()
				kind := b.active.kind
				if kind == empty || kind > shapeL || seen[kind] {
					t.Fatalf("invalid or repeated CPU shape %d", kind)
				}
				seen[kind] = true
			}
		}
	}
}

func TestComputerDifficulty(t *testing.T) {
	// The same four-row well requires one turn and a drop on each level.
	var elapsed [hard + 1]int
	for level := easy; level <= hard; level++ {
		var bot computer
		g := benchmarkGame(4)
		for tick := range 2 * updateHz {
			dt := tickDuration(tick)
			event := g.update(bot.read(&g, dt, level), dt)
			if event.clearing == 4 {
				elapsed[level] = tick + 1
				break
			}
		}
	}
	if !(elapsed[easy] > elapsed[medium] && elapsed[medium] > elapsed[hard] && elapsed[hard] > 0) {
		t.Fatalf("unexpected ticks to clear for Easy, Medium, Hard: %v", elapsed[1:])
	}

	// A T on an empty field has several good landing spots. Only Hard
	// should change its choice based on which piece comes next.
	g := benchmarkGame(0)
	g.enter(shapeT)
	g.next[0] = shapeO
	one, two := bestPlacement(g, medium), bestPlacement(g, hard)
	g.next[0] = shapeS
	if bestPlacement(g, medium) != one || bestPlacement(g, hard).dx == two.dx {
		t.Fatal("only Hard should plan the next drop as well")
	}
}
