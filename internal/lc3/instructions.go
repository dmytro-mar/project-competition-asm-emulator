package lc3

import (
	"fmt"

	"github.com/dmytro-mar/project-competition/internal/machine"
)

const (
	opBR   = 0x0
	opADD  = 0x1
	opLD   = 0x2
	opST   = 0x3
	opJSR  = 0x4
	opAND  = 0x5
	opLDR  = 0x6
	opSTR  = 0x7
	opRTI  = 0x8
	opNOT  = 0x9
	opLDI  = 0xA
	opSTI  = 0xB
	opJMP  = 0xC
	opRES  = 0xD
	opLEA  = 0xE
	opTRAP = 0xF
)

func (CPU) Execute(m *machine.Machine, word uint32) error {
	dr := bits(word, 11, 9)
	sr1 := bits(word, 8, 6)
	off9 := signExtend(bits(word, 8, 0), 9)
	off6 := signExtend(bits(word, 5, 0), 6)

	switch op := word >> 12; op {
	case opADD, opAND:
		b := signExtend(bits(word, 4, 0), 5)
		if bits(word, 5, 5) == 0 {
			b = m.Regs[bits(word, 2, 0)]
		}

		if op == opAND {
			setReg(m, dr, m.Regs[sr1]&b)
		} else {
			setReg(m, dr, m.Regs[sr1]+b)
		}

	case opNOT:
		setReg(m, dr, ^m.Regs[sr1])

	case opBR:
		if dr&m.Status != 0 {
			m.PC = wrap(m.PC + off9)
		}

	case opJMP:
		m.PC = m.Regs[sr1]

	case opJSR:
		// The target is read before R7 is overwritten so that JSRR R7 jumps to the old R7,
		// as the LC-3 spec requires; the jmeiners reference VM gets this case wrong.
		target := m.Regs[sr1]
		if bits(word, 11, 11) == 1 {
			target = wrap(m.PC + signExtend(bits(word, 10, 0), 11))
		}

		m.Regs[R7] = m.PC
		m.PC = target

	case opLD:
		setReg(m, dr, m.Memory.Read(wrap(m.PC+off9)))

	case opLDI:
		setReg(m, dr, m.Memory.Read(m.Memory.Read(wrap(m.PC+off9))))

	case opLDR:
		setReg(m, dr, m.Memory.Read(wrap(m.Regs[sr1]+off6)))

	case opLEA:
		// Sets the condition flags like the jmeiners reference VM does; the 3rd-edition LC-3 spec does not.
		setReg(m, dr, m.PC+off9)

	case opST:
		m.Memory.Write(wrap(m.PC+off9), m.Regs[dr])

	case opSTI:
		m.Memory.Write(m.Memory.Read(wrap(m.PC+off9)), m.Regs[dr])

	case opSTR:
		m.Memory.Write(wrap(m.Regs[sr1]+off6), m.Regs[dr])

	case opTRAP:
		m.Regs[R7] = m.PC
		m.PC = m.Memory.Read(bits(word, 7, 0))

	// Privilege levels were dropped from this LC-3, so RTI has nothing to return to.
	case opRTI, opRES:
		return fmt.Errorf("%w %04b in x%04X", ErrIllegalOpcode, op, word)
	}

	return nil
}
