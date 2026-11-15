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
}

func (b *bus) Size() int {
	return b.ram.Size()
}

func (b *bus) Read(addr uint32) uint32 {
	switch addr {
	case KBSR:
		if b.m.Console.KeyReady() {
			return statusReady
		}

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

func (b *bus) Write(addr, value uint32) {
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
