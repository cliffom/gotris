package main

import (
	"strings"

	"github.com/cliffom/turbo-go/graphics"
)

// Five pixels per row, most significant pixel on the left.
var glyphs = map[rune][7]byte{
	'A': {14, 17, 17, 31, 17, 17, 17},
	'B': {30, 17, 17, 30, 17, 17, 30},
	'C': {15, 16, 16, 16, 16, 16, 15},
	'D': {30, 17, 17, 17, 17, 17, 30},
	'E': {31, 16, 16, 30, 16, 16, 31},
	'F': {31, 16, 16, 30, 16, 16, 16},
	'G': {15, 16, 16, 23, 17, 17, 15},
	'H': {17, 17, 17, 31, 17, 17, 17},
	'I': {31, 4, 4, 4, 4, 4, 31},
	'L': {16, 16, 16, 16, 16, 16, 31},
	'M': {17, 27, 21, 21, 17, 17, 17},
	'N': {17, 25, 25, 21, 19, 19, 17},
	'O': {14, 17, 17, 17, 17, 17, 14},
	'P': {30, 17, 17, 30, 16, 16, 16},
	'Q': {14, 17, 17, 17, 21, 18, 13},
	'R': {30, 17, 17, 30, 20, 18, 17},
	'S': {15, 16, 16, 14, 1, 1, 30},
	'T': {31, 4, 4, 4, 4, 4, 4},
	'U': {17, 17, 17, 17, 17, 17, 14},
	'V': {17, 17, 17, 17, 17, 10, 4},
	'W': {17, 17, 17, 21, 21, 27, 17},
	'X': {17, 17, 10, 4, 10, 17, 17},
	'Z': {31, 1, 2, 4, 8, 16, 31},
	'0': {14, 17, 19, 21, 25, 17, 14},
	'1': {4, 12, 4, 4, 4, 4, 14},
	'2': {14, 17, 1, 2, 4, 8, 31},
	'3': {30, 1, 1, 14, 1, 1, 30},
	'4': {2, 6, 10, 18, 31, 2, 2},
	'5': {31, 16, 16, 30, 1, 1, 30},
	'6': {14, 16, 16, 30, 17, 17, 14},
	'7': {31, 1, 2, 4, 8, 8, 8},
	'8': {14, 17, 17, 14, 17, 17, 14},
	'9': {14, 17, 17, 15, 1, 1, 14},
	'+': {0, 4, 4, 31, 4, 4, 0},
	'-': {0, 0, 0, 31, 0, 0, 0},
	'<': {0, 4, 8, 31, 8, 4, 0},
	'>': {0, 4, 2, 31, 2, 4, 0},
	'^': {0, 4, 14, 21, 4, 4, 0},
	'v': {0, 4, 4, 21, 14, 4, 0},
}

// Labels use a five-column ASCII font with one column between glyphs.
const glyphWidth = 5

type spriteFont struct {
	ink     graphics.Color
	sprites [128]*graphics.Sprite
}

// Build each color once. An empty subset includes the whole alphabet.
func newFont(ink graphics.Color, subset string) *spriteFont {
	font := spriteFont{ink: ink}
	for ch, glyph := range glyphs {
		if subset != "" && !strings.ContainsRune(subset, ch) {
			continue
		}
		var rows [7]string
		for y, bits := range glyph {
			var row [glyphWidth]byte
			for x := range row {
				row[x] = ' '
				if bits&(1<<(glyphWidth-1-x)) != 0 {
					row[x] = '#'
				}
			}
			rows[y] = string(row[:])
		}
		font.sprites[ch] = monochromeSprite(rows[:], ink)
	}
	return &font
}

var (
	ivoryFont = newFont(ivory, "")
	goldFont  = newFont(gold, "")
	lilacFont = newFont(lilac, "")
)

func textWidth(text string) int {
	return (glyphWidth+1)*len(text) - 1
}

func label(s *graphics.Canvas, center, top, scale int, str string, font *spriteFont) {
	x := center - textWidth(str)*scale/2
	for _, ch := range str {
		// DrawSprite skips nil entries, including spaces.
		if ch < rune(len(font.sprites)) {
			s.DrawSprite(x, top, font.sprites[ch], scale)
		}
		x += (glyphWidth + 1) * scale
	}
}
