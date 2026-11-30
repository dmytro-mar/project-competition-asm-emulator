package lc3

import (
	"strings"

	"github.com/dmytro-mar/project-competition/internal/machine"
)

// The popup box spans the screen's width at its bottom: a frame, one pixel of padding, then the
// text in 4x6 cells, which leaves 3 pixels each side of 30 columns.
const (
	cellW = 4
	cellH = 6

	boxHeight = 1 + 1 + OverlayRows*cellH + 1
	boxTop    = ScreenHeight - boxHeight
	textLeft  = 4
	textTop   = 2

	popupInk = 0x7FFF

	// The palette's lightest colour, #f7f0f5, as near as 15-bit RGB gets.
	monoInk = 0x7BDE
)

// font is the display's character generator: 3x5 glyphs, with a sixth row for descenders.
var font = func() map[byte][]string {
	rows := map[byte]string{
		' ': "... ... ... ... ...", '!': ".#. .#. .#. ... .#.", '"': "#.# #.# ... ... ...",
		'#': "#.# ### #.# ### #.#", '$': ".## ##. .#. .## ##.", '%': "#.. ..# .#. #.. ..#",
		'&': "##. ##. ### #.# .##", '\'': ".#. .#. ... ... ...", '(': "..# .#. .#. .#. ..#",
		')': "#.. .#. .#. .#. #..", '*': "#.# .#. #.# ... ...", '+': "... .#. ### .#. ...",
		',': "... ... ... .#. #..", '-': "... ... ### ... ...", '.': "... ... ... ... .#.",
		'/': "..# ..# .#. #.. #..", '0': "### #.# #.# #.# ###", '1': ".#. ##. .#. .#. ###",
		'2': "##. ..# .#. #.. ###", '3': "##. ..# .#. ..# ##.", '4': "#.# #.# ### ..# ..#",
		'5': "### #.. ##. ..# ##.", '6': ".## #.. ### #.# ###", '7': "### ..# .#. #.. #..",
		'8': "### #.# ### #.# ###", '9': "### #.# ### ..# ##.", ':': "... .#. ... .#. ...",
		';': "... .#. ... .#. #..", '<': "..# .#. #.. .#. ..#", '=': "... ### ... ### ...",
		'>': "#.. .#. ..# .#. #..", '?': "##. ..# .#. ... .#.", '@': ".#. #.# ### #.. .##",
		'A': ".#. #.# ### #.# #.#", 'B': "##. #.# ##. #.# ##.", 'C': ".## #.. #.. #.. .##",
		'D': "##. #.# #.# #.# ##.", 'E': "### #.. ### #.. ###", 'F': "### #.. ### #.. #..",
		'G': ".## #.. #.# #.# .##", 'H': "#.# #.# ### #.# #.#", 'I': "### .#. .#. .#. ###",
		'J': "..# ..# ..# #.# .#.", 'K': "#.# #.# ##. #.# #.#", 'L': "#.. #.. #.. #.. ###",
		'M': "#.# ### ### #.# #.#", 'N': "##. #.# #.# #.# #.#", 'O': ".#. #.# #.# #.# .#.",
		'P': "##. #.# ##. #.. #..", 'Q': ".#. #.# #.# ##. .##", 'R': "##. #.# ##. #.# #.#",
		'S': ".## #.. .#. ..# ##.", 'T': "### .#. .#. .#. .#.", 'U': "#.# #.# #.# #.# ###",
		'V': "#.# #.# #.# .#. .#.", 'W': "#.# #.# ### ### #.#", 'X': "#.# #.# .#. #.# #.#",
		'Y': "#.# #.# .#. .#. .#.", 'Z': "### ..# .#. #.. ###", '[': "##. #.. #.. #.. ##.",
		'\\': "#.. #.. .#. ..# ..#", ']': ".## ..# ..# ..# .##", '^': ".#. #.# ... ... ...",
		'_': "... ... ... ... ###", '`': "#.. .#. ... ... ...",
		'a': "... ##. .## #.# ###", 'b': "#.. ##. #.# #.# ##.", 'c': "... .## #.. #.. .##",
		'd': "..# .## #.# #.# .##", 'e': "... .## ### #.. .##", 'f': "..# .#. ### .#. .#.",
		'g': "... .## #.# .## ..# ##.", 'h': "#.. ##. #.# #.# #.#", 'i': ".#. ... ##. .#. ###",
		'j': "..# ... ..# ..# ..# ##.", 'k': "#.. #.# ##. ##. #.#", 'l': "##. .#. .#. .#. ###",
		'm': "... #.# ### #.# #.#", 'n': "... ##. #.# #.# #.#", 'o': "... .#. #.# #.# .#.",
		'p': "... ##. #.# ##. #.. #..", 'q': "... .## #.# .## ..# ..#", 'r': "... #.# ##. #.. #..",
		's': "... .## ##. ..# ##.", 't': ".#. ### .#. .#. ..#", 'u': "... #.# #.# #.# .##",
		'v': "... #.# #.# #.# .#.", 'w': "... #.# #.# ### #.#", 'x': "... #.# .#. .#. #.#",
		'y': "... #.# #.# .## ..# ##.", 'z': "... ### .#. #.. ###", '{': "..# .#. ##. .#. ..#",
		'|': ".#. .#. .#. .#. .#.", '}': "#.. .#. .## .#. #..", '~': "... ##. .## ... ...",
	}

	glyphs := make(map[byte][]string, len(rows))
	for c, r := range rows {
		glyphs[c] = strings.Fields(r)
	}

	return glyphs
}()

// ComposeScreen lays the popup, when shown, over frame: video memory read row by row. The
// popup is drawn into the published frame only, never into video memory, so programs that
// read pixels back still see their own picture under it.
func ComposeScreen(m *machine.Machine, frame []uint32) {
	ink := uint32(popupInk)

	if b, ok := m.Memory.(*bus); ok && b.display == MonoDisplay {
		ink = monoInk

		for i, w := range frame {
			if w != 0 {
				frame[i] = monoInk
			}
		}
	}

	if m.Memory.Read(OVCR)&OverlayShown == 0 {
		return
	}

	set := func(x, y int, colour uint32) {
		frame[(boxTop+y)*ScreenWidth+x] = colour
	}

	for y := range boxHeight {
		for x := range ScreenWidth {
			edge := y == 0 || y == boxHeight-1 || x == 0 || x == ScreenWidth-1
			if edge {
				set(x, y, ink)
			} else {
				set(x, y, 0)
			}
		}
	}

	for row := range OverlayRows {
		for col := range OverlayCols {
			code := m.Memory.Read(OverlayStart + uint32(row*OverlayCols+col))
			if code > '~' {
				continue
			}

			for gy, line := range font[byte(code)] {
				for gx, dot := range line {
					if dot == '#' {
						set(textLeft+col*cellW+gx, textTop+row*cellH+gy, ink)
					}
				}
			}
		}
	}
}
