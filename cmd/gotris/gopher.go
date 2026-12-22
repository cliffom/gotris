package main

import (
	"slices"

	graphics "github.com/cliffom/turbo-graphics"
)

type gopherFace int

const (
	openEyes gopherFace = iota
	halfEyes
	closedEyes
	cheering
	nervous
	knockedOut
	sleeping
	faceCount
)

type gopherSprites [faceCount]*graphics.Sprite

var (
	blueGopher  = gopherFrames(gopherBlue)
	coralGopher = gopherFrames(colors[shapeZ])
	robotGopher = robotFrames()
)

// A short dip, an eight-pixel hop and a smaller rebound, at 60 Hz.
var gopherBounce = [...]int{1, 2, 2, -1, -4, -6, -7, -8, -8, -8, -7, -6, -4, -1, 2, 3, 2, 0, -1, -2, -2, -1}

func blink(tick, first, period int) gopherFace {
	if age := tick - first; age >= 0 {
		// Half shut for two ticks on either side of a four-tick blink.
		switch age % period {
		case 0, 1, 6, 7:
			return halfEyes
		case 2, 3, 4, 5:
			return closedEyes
		}
	}
	return openEyes
}

type iconPalette struct{ light, face, shade graphics.Color }

var gopherBlue = iconPalette{0x92edff, 0x29c6ed, 0x1686b7}

// The two gophers face each other in PvP. The CPU keeps the round ears
// and buck teeth, with gold lights and a visor in place of the eyes.
var gopherIcon = []string{
	"         hhhhhhhh         ",
	"  hhhh hhhhhfffffff hhhh  ",
	" hhffffhhhffffffffffffffs ",
	"hhfsffhhffffffffffffffssfs",
	"hfppsfhffffffffffffffsppfs",
	"hfppfhfwwwwfffffwwwwffppfs",
	"hspshhwwwwwwfffwwwwwwffsfs",
	" fsfhwwwwnnwwfwwwwnnwwfss ",
	"  sshwwwnwnnwfwwwnwnnwfs  ",
	"   hfwwwnnnnwfwwwnnnnws   ",
	"   hfwwwwnnwwfwwwwnnwws   ",
	"   hffwwwwwwfffwwwwwwfs   ",
	"   hfffddddfnnnnfddddfs   ",
	"   hfbbbffppnnnnppffbbs   ",
	"   hfffffppppnnppppffss   ",
	"   hfffffppppppppppffss   ",
	"   hfffffoponnnnopoffss   ",
	"   fffffffonwwdwwnoffss   ",
	"    fffffffnwwdwwnffss    ",
	"    fsfffffnwwdwwnfsss    ",
	"    ffppppssnnnnppppfs    ",
	"    hfwpwpsssssspwpwps    ",
	"    fppppppffffpppppps    ",
	"     oooooossssoooooo     ",
}

var robotGopherIcon = []string{
	"            gg            ",
	"           gwgg           ",
	"            gg            ",
	"  hhhh      ss      hhhh  ",
	" hffffshhhhhhhhhhhhsffffh ",
	"hhfsshhwwhfffffffffhhssffs",
	"hfsgshwwhffffffffffffsgsfs",
	"hsggshfffffffffffffffsggss",
	"hsgshfnnnnnnnnnnnnnnfssgss",
	" hssfnnnnnnnnnnnnnnnnfsss ",
	"  shfnnggggnnnnggggnnfss  ",
	"   hfnngwggnnnngwggnnfs   ",
	"   hfnnggggnnnnggggnnfs   ",
	"   hfnnggggnnnnggggnnfs   ",
	"   hffnnnnhhhhhhnnnnffs   ",
	"   hffssshhnnnnhhsssffs   ",
	"   hfgffhhhnnnnhhhffgfs   ",
	"   ffggfhfffnnfffhfggss   ",
	"    fffffhnnnnnnhfffss    ",
	"    sfffffnwwdwwnffsss    ",
	"     sssssnwwdwwnssss     ",
	"       ssfnwwdwwnss       ",
	"     hhhffsnnnnsffhhh     ",
	"    hfffsssggggsssfffs    ",
}

func gopherFrames(c iconPalette) gopherSprites {
	return makeFaces(c, gopherIcon, 5, [faceCount][]string{
		halfEyes: {
			"hfppfhffffffffffffffffppfs",
			"hspshhfffffffffffffffffsfs",
			" fsfhfssssssfffssssssffss ",
			"  sshwwwwnnnwfwwwwnnnwfs  ",
			"   hfwwwnnnnwfwwwnnnnws   ",
			"   hffwwwnnwfffwwwnnwfs   ",
			"   hfffddddfffffddddffs   ",
			"   hffffffffnnnnffffffs   ",
		},
		closedEyes: {
			"hfppfhffffffffffffffffppfs",
			"hspshhfffffffffffffffffsfs",
			" fsfhffffffffffffffffffss ",
			"  sshffnnnnfffffnnnnfffs  ",
			"   hffnffffnfffnffffnfs   ",
			"   hffffffffffffffffffs   ",
			"   hffffffffffffffffffs   ",
			"   hffffffffnnnnffffffs   ",
		},
		cheering: {
			"hfppfhffffffffffffffffppfs",
			"hspshhfffffffffffffffffsfs",
			" fsfhfffnnfffffffnnffffss ",
			"  sshffnnnnfffffnnnnfffs  ",
			"   hffnnffnnfffnnffnnfs   ",
			"   hffnffffnfffnffffnfs   ",
			"  ppffffffffffffffffffpp  ",
			" ppppfffffffnnnnfffffpppp ",
			"pwpwpbbbffppnnnnppffbpwpwp",
			"pppppffffppppnnppppffppppp",
			"opppofffonppppppppnofopppo",
			" ooofffffonwwdwwnnoffsooo ",
			"  hfffffffnwwdwwnnfffffs  ",
			"   fffffffnnnnnnnnffsss   ",
			"    fsfffffnnbbnnffsss    ",
			"    fssffffonnnnoffsss    ",
			"     hfssssssssssssss     ",
			"      fffffffffffffs      ",
			"       ssssssssssss       ",
		},
		nervous: {
			"hfppfffffnnffffnnfffffppfs",
			"hspshfnnwwwwfffwwwwnnffsfs",
			" fsfhwwwwwwwwfwwwwwwwwfss ",
			"  sshwwwwnnwwfwwwwnnwwfs  ",
			"   hfwwwwnnwwfwwwwnnwws   ",
			"   hfwwwwwwwwfwwwwwwwws   ",
			"   hffwwwwwwfffwwwwwwfs   ",
			"   hfffddddfnnnnfddddfs   ",
			"   hffffffppnnnnppffffs   ",
			"   hfffffppppnnppppffss   ",
			"   hfffffppppppppppffss   ",
			"   hfffffpppnnnnpppffss   ",
			"   ffffffpnwwdwwnnpffss   ",
			"    ffffonwwdwwnnnoffs    ",
			"    fsfffonndddnnoffss    ",
		},
		knockedOut: {
			"hfppfhffffffffffffffffppfs",
			"hspshfnnffnnfffnnffnnffsfs",
			" fsfhffnnnnfffffnnnnfffss ",
			"  sshfffnnfffffffnnffffs  ",
			"   hfffnnnnfffffnnnnffs   ",
			"   hffnnffnnfffnnffnnfs   ",
			"   hffffffffffffffffffs   ",
			"   hffffffffnnnnffffffs   ",
		},
		sleeping: {
			"hfppfhffffffffffffffffppfs",
			"hspshhfffffffffffffffffsfs",
			" fsfhffffffffffffffffffss ",
			"  sshffffffffffffffffffs  ",
			"   hffnffffnfffnffffnfs   ",
			"   hfffnnnnfffffnnnnffs   ",
			"   hfbbbfffffffffffbbbs   ",
			"   hffffffffnnnnffffffs   ",
			"   hffffffppnnnnppffffs   ",
		},
	})
}

func robotFrames() gopherSprites {
	return makeFaces(colors[shapeJ], robotGopherIcon, 10, [faceCount][]string{
		halfEyes: {
			"  shfnnnnnnnnnnnnnnnnfss  ",
			"   hfnnggggnnnnggggnnfs   ",
			"   hfnnggggnnnnggggnnfs   ",
			"   hfnnnnnnnnnnnnnnnnfs   ",
		},
		closedEyes: {
			"  shfnnnnnnnnnnnnnnnnfss  ",
			"   hfnnnnnnnnnnnnnnnnfs   ",
			"   hfnnggggnnnnggggnnfs   ",
			"   hfnnnnnnnnnnnnnnnnfs   ",
		},
		cheering: {
			"  shfnnnggnnnnnnggnnnfss  ",
			"   hfnnggggnnnnggggnnfs   ",
			"   hfnggnnggnnggnnggnfs   ",
			"   hfngnnnngnngnnnngnfs   ",
		},
		nervous: {
			"  shfnnnngggnngggnnnnfss  ",
			"   hfngggnnnnnnnngggnfs   ",
			"   hfnnnggnnnnnnggnnnfs   ",
			"   hfnnnggnnnnnnggnnnfs   ",
		},
		knockedOut: {
			"  shfnggnnggnnggnnggnfss  ",
			"   hfnnggggnnnnggggnnfs   ",
			"   hfnnggggnnnnggggnnfs   ",
			"   hfnggnnggnnggnnggnfs   ",
		},
		sleeping: {
			"  shfnnnnnnnnnnnnnnnnfss  ",
			"   hfnnnnnnnnnnnnnnnnfs   ",
			"   hfnnddddnnnnddddnnfs   ",
			"   hfnnnnnnnnnnnnnnnnfs   ",
		},
	})
}

// Each expression replaces a run of rows beginning at the eyes.
func makeFaces(c iconPalette, art []string, eyeRow int, changes [faceCount][]string) gopherSprites {
	inks := map[rune]graphics.Color{
		'h': c.light, 'f': c.face, 's': c.shade,
		'n': night, 'w': 0xfffcf6, 'd': 0xb3c2e4, 'g': gold,
		'p': 0xffd99f, 'o': 0xd97954, 'b': 0xff98af,
	}
	var frames gopherSprites
	for face, patch := range changes {
		rows := slices.Clone(art)
		copy(rows[eyeRow:], patch)
		frames[face] = graphics.MustNewSprite(rows, inks)
	}
	return frames
}
