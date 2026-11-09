package lc3

import (
	"errors"
	"fmt"

	"github.com/dmytro-mar/project-competition/internal/machine"
)

const (
	FlagP = 1 << 0
	FlagZ = 1 << 1
	FlagN = 1 << 2

	ResetPC     = 0x3000
	MemoryWords = 1 << 16
	R7          = 7
)

var ErrIllegalOpcode = errors.New("illegal opcode")

type CPU struct{}

func New() *machine.Machine {
	return machine.New(CPU{}, machine.NewMemory16(MemoryWords))
}

func (CPU) Name() string       { return "lc3" }
func (CPU) RegisterCount() int { return 8 }

func (CPU) Reset(m *machine.Machine) {
	m.PC = ResetPC
	m.Status = FlagZ
}

func (CPU) Fetch(m *machine.Machine) uint32 {
	word := m.Memory.Read(m.PC)
	m.PC = wrap(m.PC + 1)

	return word
}

func (CPU) Decode(word uint32) (machine.Instruction, error) {
	dr := bits(word, 11, 9)
	sr1 := bits(word, 8, 6)
	off9 := signExtend(bits(word, 8, 0), 9)
	off6 := signExtend(bits(word, 5, 0), 6)

	switch op := word >> 12; op {
	case 0x0:
		return br{nzp: dr, offset: off9}, nil
	case 0x1, 0x5:
		a := alu{and: op == 0x5, dr: dr, sr1: sr1}
		if bits(word, 5, 5) == 1 {
			a.immediate, a.imm = true, signExtend(bits(word, 4, 0), 5)
		} else {
			a.sr2 = bits(word, 2, 0)
		}

		return a, nil
	case 0x2:
		return ld{dr: dr, offset: off9}, nil
	case 0x3:
		return st{sr: dr, offset: off9}, nil
	case 0x4:
		if bits(word, 11, 11) == 1 {
			return jsr{offset: signExtend(bits(word, 10, 0), 11)}, nil
		}

		return jsrr{base: sr1}, nil
	case 0x6:
		return ldr{dr: dr, base: sr1, offset: off6}, nil
	case 0x7:
		return str{sr: dr, base: sr1, offset: off6}, nil
	case 0x9:
		return not{dr: dr, sr: sr1}, nil
	case 0xA:
		return ldi{dr: dr, offset: off9}, nil
	case 0xB:
		return sti{sr: dr, offset: off9}, nil
	case 0xC:
		return jmp{base: sr1}, nil
	case 0xE:
		return lea{dr: dr, offset: off9}, nil
	case 0xF:
		return trap{vector: bits(word, 7, 0)}, nil
	default:
		return nil, fmt.Errorf("%w %04b in x%04X", ErrIllegalOpcode, op, word)
	}
}

func bits(word uint32, hi, lo uint) uint32 {
	return word >> lo & (1<<(hi-lo+1) - 1)
}

func signExtend(v uint32, width uint) uint32 {
	if v&(1<<(width-1)) != 0 {
		v |= 0xFFFF << width
	}

	return wrap(v)
}

func wrap(v uint32) uint32 {
	return v & 0xFFFF
}

func setFlags(m *machine.Machine, v uint32) {
	switch {
	case v == 0:
		m.Status = FlagZ
	case v&0x8000 != 0:
		m.Status = FlagN
	default:
		m.Status = FlagP
	}
}

func setReg(m *machine.Machine, r, v uint32) {
	m.Regs[r] = wrap(v)
	setFlags(m, m.Regs[r])
}
