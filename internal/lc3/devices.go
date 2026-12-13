package lc3

import (
	"fmt"
	"slices"

	"github.com/dmytro-mar/project-competition/internal/machine"
)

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

	display Display
	drawn   bool

	// ramWords is how much user memory from x3000 is installed; 0 means all of it, up to video
	// memory. The OS area below x3000 and the devices from xC000 are always there.
	ramWords int
	fault    error

	// The OS lives in ordinary memory that a stray program can overwrite, so reset puts it back.
	systemOrigin uint32
	system       []uint32
}

// Display is the monitor model. Cheaper models have less: a text display has no video memory
// at all, and a mono one shows every lit pixel in one colour.
type Display int

const (
	ColourDisplay Display = iota
	MonoDisplay
	TextDisplay
)

// SetDisplay swaps the monitor. A text display also drops the popup, since it has no picture
// for the popup to sit over.
func SetDisplay(m *machine.Machine, d Display) {
	b, ok := m.Memory.(*bus)
	if !ok {
		return
	}

	b.display = d

	if d == TextDisplay {
		b.drawn = false
		b.ram.Write(OVCR, 0)
	}
}

func isVideo(addr uint32) bool {
	return addr >= VideoStart && addr <= videoEnd
}

// SetRAM installs words of user memory from x3000; 0 installs all of it.
func SetRAM(m *machine.Machine, words int) {
	if b, ok := m.Memory.(*bus); ok {
		b.ramWords = words
	}
}

func (b *bus) missingRAM(addr uint32) bool {
	return b.ramWords > 0 && addr >= ResetPC+uint32(b.ramWords) && addr < VideoStart
}

func (b *bus) noRAM(addr uint32) {
	if b.fault == nil {
		b.fault = fmt.Errorf("no RAM at x%04X: only %s are installed", addr, b.installed())
	}
}

func (b *bus) installed() string {
	return fmt.Sprintf("%d words (x%04X-x%04X)", b.ramWords, ResetPC, ResetPC+b.ramWords-1)
}

// CheckLoad keeps programs in the user RAM that is installed. A program loaded over the OS would
// get its memory for free and could rewrite the traps, and one past the installed RAM would fail
// halfway through running instead of when loaded.
func (b *bus) CheckLoad(origin uint32, count int) error {
	if count == 0 {
		return nil
	}

	first, last := origin, origin+uint32(count)-1

	end := uint32(VideoStart - 1)
	if b.ramWords > 0 {
		end = ResetPC + uint32(b.ramWords) - 1
	}

	switch {
	case first >= ResetPC && last <= end:
		return nil
	case first >= ResetPC && last < VideoStart:
		return fmt.Errorf("program at x%04X-x%04X does not fit: only %s of RAM are installed", first, last, b.installed())
	default:
		return fmt.Errorf("program at x%04X-x%04X is outside user RAM: programs load from x%04X to x%04X; the OS is below x%04X and video memory starts at x%04X",
			first, last, ResetPC, end, ResetPC, VideoStart)
	}
}

// LoadSystem loads the OS, the one program that lives outside user RAM, and keeps it to restore on reset.
func LoadSystem(m *machine.Machine, origin uint32, words []uint32) error {
	b, ok := m.Memory.(*bus)
	if !ok || int(origin)+len(words) > b.Size() {
		return fmt.Errorf("system image of %d words at x%04X does not fit in memory", len(words), origin)
	}

	b.systemOrigin = origin
	b.system = slices.Clone(words)
	b.restoreSystem()

	return nil
}

func (b *bus) restoreSystem() {
	for i, w := range b.system {
		b.ram.Write(b.systemOrigin+uint32(i), w)
	}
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
		if b.display != TextDisplay {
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
		if b.missingRAM(addr) {
			b.noRAM(addr)
			return 0
		}

		if b.display == TextDisplay && isVideo(addr) {
			return 0
		}

		return b.ram.Read(addr)
	}
}

// Peek reads the keyboard registers without taking the key or counting as a poll; every other
// address reads as usual.
func (b *bus) Peek(addr uint32) uint32 {
	switch addr {
	case KBSR:
		if b.m.Console.KeyReady() {
			return statusReady
		}

		return 0
	case KBDR:
		return uint32(b.m.Console.PeekKey())
	default:
		return b.Read(addr)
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
		if b.missingRAM(addr) {
			b.noRAM(addr)
			return
		}

		if isVideo(addr) {
			if b.display == TextDisplay {
				return
			}

			b.drawn = true
		}

		b.ram.Write(addr, value)
	}
}
