package lc3

import (
	"fmt"

	"github.com/dmytro-mar/project-competition/internal/machine"
)

const (
	OpBR   = 0x0
	OpADD  = 0x1
	OpLD   = 0x2
	OpST   = 0x3
	OpJSR  = 0x4
	OpAND  = 0x5
	OpLDR  = 0x6
	OpSTR  = 0x7
	OpRTI  = 0x8
	OpNOT  = 0x9
	OpLDI  = 0xA
	OpSTI  = 0xB
	OpJMP  = 0xC
	OpRES  = 0xD
	OpLEA  = 0xE
	OpTRAP = 0xF
)

const (
	TrapGETC  = 0x20
	TrapOUT   = 0x21
	TrapPUTS  = 0x22
	TrapIN    = 0x23
	TrapPUTSP = 0x24
	TrapHALT  = 0x25

	// TrapDrawPixel is this game's own addition to the standard trap routines.
	TrapDrawPixel = 0x26
)

func (CPU) Execute(m *machine.Machine, word uint32) error {
	dr := bits(word, 11, 9)
	sr1 := bits(word, 8, 6)
	off9 := signExtend(bits(word, 8, 0), 9)
	off6 := signExtend(bits(word, 5, 0), 6)

	switch op := word >> 12; op {
	case OpADD, OpAND:
		b := signExtend(bits(word, 4, 0), 5)
		if bits(word, 5, 5) == 0 {
			b = m.Regs[bits(word, 2, 0)]
		}

		if op == OpAND {
			setReg(m, dr, m.Regs[sr1]&b)
		} else {
			setReg(m, dr, m.Regs[sr1]+b)
		}

	case OpNOT:
		setReg(m, dr, ^m.Regs[sr1])

	case OpBR:
		if dr&m.Status != 0 {
			m.PC = wrap(m.PC + off9)
		}

	case OpJMP:
		m.PC = m.Regs[sr1]

	case OpJSR:
		// The target is read before R7 is overwritten so that JSRR R7 jumps to the old R7,
		// as the LC-3 spec requires; the jmeiners reference VM gets this case wrong.
		target := m.Regs[sr1]
		if bits(word, 11, 11) == 1 {
			target = wrap(m.PC + signExtend(bits(word, 10, 0), 11))
		}

		m.Regs[R7] = m.PC
		m.PC = target

	case OpLD:
		setReg(m, dr, m.Memory.Read(wrap(m.PC+off9)))

	case OpLDI:
		setReg(m, dr, m.Memory.Read(m.Memory.Read(wrap(m.PC+off9))))

	case OpLDR:
		setReg(m, dr, m.Memory.Read(wrap(m.Regs[sr1]+off6)))

	case OpLEA:
		// Sets the condition flags like the jmeiners reference VM does; the 3rd-edition LC-3 spec does not.
		setReg(m, dr, m.PC+off9)

	case OpST:
		m.Memory.Write(wrap(m.PC+off9), m.Regs[dr])

	case OpSTI:
		m.Memory.Write(m.Memory.Read(wrap(m.PC+off9)), m.Regs[dr])

	case OpSTR:
		m.Memory.Write(wrap(m.Regs[sr1]+off6), m.Regs[dr])

	case OpTRAP:
		m.Regs[R7] = m.PC
		m.PC = m.Memory.Read(bits(word, 7, 0))

	// Privilege levels were dropped from this LC-3, so RTI has nothing to return to.
	case OpRTI, OpRES:
		return fmt.Errorf("%w %04b in x%04X", ErrIllegalOpcode, op, word)
	}

	return nil
}
