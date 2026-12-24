package main

import graphics "github.com/cliffom/turbo-graphics"

const (
	selectedFill graphics.Color = 0x252051
	modeScale                   = 4
	detailScale                 = 2
	jumpRoom                    = 8
)

const disabledArrow graphics.Color = 0x595582

// Center the resting artwork and the two text rows as one group. The
// extra space used by the bounce is outside the visible portrait.
func cardRows(s *graphics.Canvas) (avatar, name, detail int) {
	const gap = 20
	avatarHeight := blueGopher[openEyes].Height() * modeScale
	contentHeight := avatarHeight + (modeScale+detailScale)*glyphHeight + 2*gap
	avatar = (s.Size().Y - contentHeight) / 2
	name = avatar + avatarHeight + gap
	detail = name + modeScale*glyphHeight + gap
	return avatar, name, detail
}

type menuRenderer struct {
	screen, logo     *graphics.Canvas
	status, settings *graphics.Canvas
	credits          *graphics.Canvas
	options          [modeCount]*graphics.Canvas
	portraits        [4]menuPortrait
}

func newMenuRenderer(screen *graphics.Canvas) *menuRenderer {
	r := &menuRenderer{
		screen:   screen,
		logo:     view(screen, 0, 54, versusWidth, 92),
		status:   view(screen, 398, 508, 364, 48),
		settings: view(screen, 420, 204, 320, dialogHeight),
		credits:  view(screen, 300, 110, 560, 480),
	}
	for i := range r.options {
		r.options[i] = view(screen, 146+i*302, 230, 264, 236)
	}
	// The two PvP portraits straddle the center with eight pixels between them.
	w := blueGopher[openEyes].Width() * modeScale
	h := blueGopher[openEyes].Height() * modeScale
	pairOffset := (w + 8) / 2
	portrait := func(mode gameMode, offset int) *graphics.Canvas {
		card := r.options[mode]
		y, _, _ := cardRows(card)
		return view(card, (card.Size().X-w)/2+offset, y-jumpRoom, w, h+jumpRoom+4)
	}
	r.portraits = [4]menuPortrait{
		{area: portrait(soloMode, 0), mode: soloMode, frames: blueGopher, firstBlink: 52, period: 239},
		{area: portrait(pvpMode, -pairOffset), mode: pvpMode, frames: blueGopher, firstBlink: 122, period: 271},
		{area: portrait(pvpMode, pairOffset), mode: pvpMode, frames: coralGopher,
			flip: graphics.FlipHorizontal, firstBlink: 166, period: 223, delay: 3},
		{area: portrait(cpuMode, 0), mode: cpuMode, frames: robotGopher, firstBlink: 213, period: 291},
	}
	return r
}

func (r *menuRenderer) draw(m menu, motion menuMotion, full bool) {
	if full {
		r.backdrop(m)
	}
	if m.dialog.page != rootPage || m.dialog.prompt != noPrompt {
		return
	}
	for i := range r.portraits {
		p := &r.portraits[i]
		selected := m.mode == p.mode
		pose := p.pose(motion, selected)
		if !full && pose == p.drawn {
			continue
		}
		fill := night
		if selected {
			fill = selectedFill
		}
		p.area.Clear(fill)
		p.area.DrawSpriteFlipped(0, jumpRoom+pose.dy, p.frames[pose.eyes], modeScale, p.flip)
		p.drawn = pose
	}
}

func (r *menuRenderer) backdrop(m menu) {
	s := r.screen
	drawLandscape(s, sunset, 104, []point{
		{-8, 433}, {186, 494}, {338, 477}, {566, 503}, {830, 461}, {978, 507}, {1108, 426},
	})
	drawLogo(r.logo, sunset, 12)
	if m.dialog.page == creditsPage {
		drawCredits(r.credits, m.connected)
		return
	}
	if m.dialog.showingOptions() || m.dialog.prompt != noPrompt {
		m.dialog.draw(r.settings, m.connected, m.muted)
		return
	}
	label(s, versusWidth/2, 176, 3, "SELECT MODE", ivory)
	s.FillRectangle(386, 185, 454, 187, gold)
	s.FillRectangle(705, 185, 773, 187, gold)
	for i, option := range r.options {
		drawOption(option, gameMode(i), m)
	}
	keys := gold
	if m.connected {
		panel(r.status)
		r.status.DrawSprite(18, 13, gamepadIcon, 2)
		label(r.status, 190, 17, 2, "CONTROLLER CONNECTED", ivory)
		player := "P1"
		if m.padPlayer() == 2 {
			player = "P2"
		}
		label(r.status, 334, 17, 2, player, gold)
		keys = lilac
	}
	hints := [...]struct {
		key, action string
		pad         padButtons
	}{
		{"< >", "MODE", padLeft | padRight}, {"^ v", "CPU LEVEL", padUp | padDown},
		{"ENTER", "START", padA}, {"O", "OPTIONS", padX}, {"ESC", "QUIT", padB},
	}
	const gap = 48
	style := textStyle(2)
	width := (len(hints) - 1) * gap
	for _, hint := range hints {
		width += graphics.TextSizeWithStyle(hint.key, style).X + 18 + graphics.TextSizeWithStyle(hint.action, style).X
		if m.connected {
			width += 38
		}
	}
	x := (s.Size().X - width) / 2
	for _, hint := range hints {
		if m.connected {
			drawPadIcon(s, x+12, 605, hint.pad)
			x += 38
		}
		s.TextWithStyle(x, 598, hint.key, style, keys)
		x += graphics.TextSizeWithStyle(hint.key, style).X + 18
		s.TextWithStyle(x, 598, hint.action, style, ivory)
		x += graphics.TextSizeWithStyle(hint.action, style).X + gap
	}
}

func drawCredits(s *graphics.Canvas, connected bool) {
	panel(s)
	w, h := s.Size().X, s.Size().Y
	center := w / 2
	label(s, center, 24, 3, "CREDITS", gold)
	s.Line(18, 62, w-19, 62, 0x38375f)
	for i, sprite := range []*graphics.Sprite{blueGopher[openEyes], coralGopher[cheering], robotGopher[openEyes]} {
		s.DrawSprite(center+(i-1)*96-sprite.Width(), 82, sprite, 2)
	}
	label(s, center, 151, 2, "GO GOPHER BY RENEE FRENCH", ivory)
	label(s, center, 178, 2, "CC BY 4.0", gold)
	label(s, center, 219, 2, "AI-GENERATED PIXEL ART", ivory)
	label(s, center, 244, 2, "NEW COLORS AND ANIMATIONS", ivory)
	s.Line(18, 278, w-19, 278, 0x38375f)
	label(s, center, 300, 2, "INDEPENDENT TURBO GRAPHICS DEMO", gold)
	label(s, center, 337, 2, "NOT AFFILIATED WITH OR ENDORSED BY", ivory)
	label(s, center, 361, 2, "THE TETRIS COMPANY OR TETRIS HOLDING, LLC", ivory)
	label(s, center, 398, 2, "SEE NOTICE FOR LICENSES AND TRADEMARKS", lilac)
	s.Line(18, h-48, w-19, h-48, 0x38375f)
	if connected {
		drawPadHint(s, center, h-27, padB, "BACK")
	} else {
		label(s, center-33, h-34, 2, "ENTER", gold)
		label(s, center+39, h-34, 2, "BACK", ivory)
	}
}

func drawOption(s *graphics.Canvas, mode gameMode, m menu) {
	center := s.Size().X / 2
	_, nameY, detailY := cardRows(s)
	ink := ivory
	if m.mode == mode {
		drawPanel(s, [4]graphics.Color{night, gold, 0xb86639, selectedFill})
		arrowY := nameY + (modeScale-detailScale)*glyphHeight/2
		label(s, center-100, arrowY, detailScale, ">", gold)
		label(s, center+100, arrowY, detailScale, "<", gold)
		ink = gold
	} else {
		panel(s)
	}
	var name, detail string
	switch mode {
	case soloMode:
		name, detail = "SOLO", "1 PLAYER"
	case pvpMode:
		name, detail = "PVP", "2 PLAYERS"
	case cpuMode:
		name, detail = "VS CPU", cpuLevels[m.level].name
		if m.mode == mode {
			// Keep both arrows in place at the ends of the difficulty range.
			up, down := gold, gold
			if m.level == hard {
				up = disabledArrow
			}
			if m.level == easy {
				down = disabledArrow
			}
			label(s, center-64, detailY, detailScale, "^", up)
			label(s, center+64, detailY, detailScale, "v", down)
		}
	}
	label(s, center, nameY, modeScale, name, ink)
	label(s, center, detailY, detailScale, detail, lilac)
}

type portraitPose struct {
	dy   int
	eyes gopherFace
}

type menuPortrait struct {
	area               *graphics.Canvas
	mode               gameMode
	frames             gopherSprites
	flip               graphics.Flip
	firstBlink, period int
	delay              int
	drawn              portraitPose
}

func (p *menuPortrait) pose(motion menuMotion, selected bool) portraitPose {
	var pose portraitPose
	if selected && motion.selectedAt != 0 {
		t := motion.tick - motion.selectedAt - p.delay
		if t >= 0 && t < len(gopherBounce) {
			pose.dy = gopherBounce[t]
		}
	}
	pose.eyes = blink(motion.tick, p.firstBlink, p.period)
	return pose
}
