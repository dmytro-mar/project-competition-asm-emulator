package lc3

import "github.com/dmytro-mar/project-competition/internal/machine"

// Device registers, at the addresses the LC-3 spec gives them.
const (
	KBSR = 0xFE00
	KBDR = 0xFE02
	DSR  = 0xFE04
	DDR  = 0xFE06
	MCR  = 0xFFFE

	// Popup overlay control: bit 15 shows the popup, bit 14 hides it once the program takes a key.
	OVCR = 0xFE08

	// Display status: bit 15 says the display can draw pixels, bit 14 that a program has drawn
	// since reset, after which the OS shows printed text in popups instead of over the picture.
	VDSR = 0xFE0A

	statusReady = 0x8000
	clockEnable = 0x8000

	OverlayShown   = 0x8000
	OverlayKeyHide = 0x4000

	DisplayGraphics = 0x8000
	DisplayDrawn    = 0x4000
)

// The popup overlay is a text plane over the bottom of the screen: one character code per word,
// row by row, drawn by the display's own font, so the OS only stores characters.
const (
	OverlayStart = 0xFE10
	OverlayCols  = 30
	OverlayRows  = 4
)

// Video memory: one 15-bit RGB word per pixel, row by row, ending just below the device registers.
const (
	VideoStart   = 0xC000
	ScreenWidth  = 128
	ScreenHeight = 124

	videoEnd = VideoStart + ScreenWidth*ScreenHeight - 1
)

// bus puts the device registers in front of RAM. It needs the machine for the console and to
// halt it, which is why New links the two after creating them.
type bus struct {
	ram *machine.Memory16
	m   *machine.Machine

	// polled is set by a keyboard check that found no key and cleared by any write. A second
	// empty check with nothing written in between means the program is only spinning on the
	// keyboard, unlike a game loop that checks once per frame and draws in between.
	polled bool

	// graphics is false for text-only displays, which have no video memory to draw into.
	graphics bool
	drawn    bool
}

func (b *bus) Size() int {
	return b.ram.Size()
}

func (b *bus) Read(addr uint32) uint32 {
	switch addr {
	case KBSR:
		if b.m.Console.KeyReady() {
			b.polled = false
			return statusReady
		}

		if b.polled {
			b.m.Console.Wait()
		}

		b.polled = true

		return 0
	case KBDR:
		if b.m.Console.KeyReady() && b.ram.Read(OVCR)&OverlayKeyHide != 0 {
			b.ram.Write(OVCR, b.ram.Read(OVCR)&^OverlayShown)
		}

		return uint32(b.m.Console.ReadKey())
	case VDSR:
		var status uint32
		if b.graphics {
			status |= DisplayGraphics
		}

		if b.drawn {
			status |= DisplayDrawn
		}

		return status
	case DSR:
		// Output is buffered without limit, so the display is always ready for the next character.
		return statusReady
	case DDR:
		return 0
	case MCR:
		// The machine only executes while its clock runs, so a program can only ever read it as enabled.
		return clockEnable
	default:
		return b.ram.Read(addr)
	}
}

func (b *bus) WriteRAM(addr, value uint32) {
	b.ram.Write(addr, value)
}

func (b *bus) Write(addr, value uint32) {
	b.polled = false

	switch addr {
	case DDR:
		b.m.Console.Print(byte(value))
	case MCR:
		if value&clockEnable == 0 {
			b.m.Halt()
		}
	case KBSR, KBDR, DSR, VDSR:
	default:
		if b.graphics && addr >= VideoStart && addr <= videoEnd {
			b.drawn = true
		}

		b.ram.Write(addr, value)
	}
}
