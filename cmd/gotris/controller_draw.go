package main

import graphics "github.com/cliffom/turbo-graphics"

// Use the physical layout reported by Turbo Graphics. Printed button names
// vary even across controllers with the same four face buttons.
var gamepadIcon = graphics.MustNewSprite([]string{
	"   hhhh      hhhh   ",
	"  hwwwwhhhhhhwwwwh  ",
	" hwwwwwwwwwwwwwwwwh ",
	" hwwnnwwwwwwwwnwwwh ",
	" wwnnnnwwsswwnwnwww ",
	" wwwnnwwwwwwwwnwwww ",
	"hwwwwwwwwwwwwwwwwwwh",
	"hwwwwsssssssssswwwwh",
	"wwwws          swwww",
	"wwws            swww",
	" ss              ss ",
}, map[rune]graphics.Color{'w': 0x59eedb, 'h': 0xb5fff1, 's': 0x219a9d, 'n': night})

func drawPadIcon(s *graphics.Canvas, x, y int, buttons padButtons) {
	const dim = 0x8185b8
	switch buttons {
	case padA, padB, padX, padY:
		for _, pos := range [...]struct {
			button padButtons
			dx, dy int
		}{{padY, 0, -8}, {padX, -8, 0}, {padB, 8, 0}, {padA, 0, 8}} {
			cx, cy := x+pos.dx, y+pos.dy
			if buttons == pos.button {
				s.FillCircle(cx, cy, 4, gold)
			} else {
				s.Circle(cx, cy, 3, dim)
				s.Circle(cx, cy, 2, dim)
			}
		}
	case padLeft | padRight, padUp | padDown, padDown, padUp:
		s.FillRectangle(x-11, y-3, x+11, y+3, dim)
		s.FillRectangle(x-3, y-11, x+3, y+11, dim)
		if buttons&padLeft != 0 {
			s.FillRectangle(x-11, y-3, x-5, y+3, gold)
			s.FillRectangle(x+5, y-3, x+11, y+3, gold)
		}
		if buttons&padUp != 0 {
			s.FillRectangle(x-3, y-11, x+3, y-5, gold)
		}
		if buttons&padDown != 0 {
			s.FillRectangle(x-3, y+5, x+3, y+11, gold)
		}
	case padStart:
		for _, dy := range [...]int{-6, 0, 6} {
			s.FillRectangle(x-9, y+dy-1, x+9, y+dy+1, gold)
		}
	case padBack:
		// The small button to the left of Start (View or Select).
		for _, d := range [...]int{0, 1} {
			s.Rectangle(x-10+d, y-9+d, x+4-d, y+3-d, gold)
		}
		s.FillRectangle(x-6, y-5, x+10, y+9, night)
		for _, d := range [...]int{0, 1} {
			s.Rectangle(x-4+d, y-3+d, x+10-d, y+9-d, gold)
		}
	case padLB | padRB:
		s.Rectangle(x-21, y-10, x-3, y+10, gold)
		s.Rectangle(x+3, y-10, x+21, y+10, gold)
		label(s, x-12, y-7, 2, "L", goldFont)
		label(s, x+12, y-7, 2, "R", goldFont)
	}
}

func drawPadHint(s *graphics.Canvas, center, y int, button padButtons, action string) {
	drawPadIcon(s, center-textWidth(action)-7, y, button)
	label(s, center+19, y-7, 2, action, ivoryFont)
}

// The two input columns also keep keyboard shortcuts discoverable when
// a controller is plugged in but the player is using the keyboard.
const padActionX = 199

func padHintY(i int) int { return 78 + i*33 }

func drawPadHelp(s *graphics.Canvas, player int) {
	panel(s)
	s.DrawSprite(18, 19, gamepadIcon, 2)
	s.Rectangle(82, 20, 119, 40, lilac)
	for y := 24; y <= 29; y += 5 {
		for x := 86; x < 116; x += 5 {
			s.FillRectangle(x, y, x+2, y+2, lilac)
		}
	}
	s.FillRectangle(92, 35, 109, 36, lilac)
	label(s, padActionX, 23, 2, helpTitle, goldFont)
	s.Line(18, 54, 261, 54, 0x38375f)
	for i, hint := range controlHints {
		key := hint.left
		if player == 2 {
			key = hint.right
		}
		y := padHintY(i)
		drawPadIcon(s, 38, y, hint.button)
		label(s, 101, y-7, 2, key, lilacFont)
		label(s, padActionX, y-7, 2, hint.action, ivoryFont)
	}
}

var controlHints = [...]struct {
	button              padButtons
	left, right, action string
}{
	{padLeft | padRight, "A D", "< >", "MOVE"},
	{padA, "W", "^", "TURN CW"},
	{padB, "Z", "J", "TURN CCW"},
	{padDown, "S", "v", "SOFT DROP"},
	{padUp, "SPACE", "K", "HARD DROP"},
	{padLB | padRB, "C", "L", holdLabel},
	{padStart, "P", "P", "PAUSE"},
	{padY, "R", "R", "MAIN MENU"},
	{padBack, helpKey, helpKey, "CLOSE HELP"},
	{0, "ESC", "ESC", "QUIT"},
}
