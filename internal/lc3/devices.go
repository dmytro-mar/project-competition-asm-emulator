package lc3

import "github.com/dmytro-mar/project-competition/internal/machine"

// Device registers, at the addresses the LC-3 spec gives them.
const (
	KBSR = 0xFE00
	KBDR = 0xFE02
	DSR  = 0xFE04
	DDR  = 0xFE06
	MCR  = 0xFFFE

	statusReady = 0x8000
	clockEnable = 0x8000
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
		return uint32(b.m.Console.ReadKey())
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
	case KBSR, KBDR, DSR:
	default:
		b.ram.Write(addr, value)
	}
}
