// Package machinetest provides a minimal ISA for exercising the machine core without a real CPU.
package machinetest

import (
	"fmt"

	"github.com/dmytro-mar/project-competition/internal/machine"
)

const (
	OpHalt = 0x0
	OpAddi = 0x1
	OpJmp  = 0x2
	OpWait = 0x3
)

func Halt() uint32                { return OpHalt << 12 }
func Addi(reg, imm uint32) uint32 { return OpAddi<<12 | (reg&3)<<8 | imm&0xFF }
func Jmp(addr uint32) uint32      { return OpJmp<<12 | addr&0xFFF }
func Wait(cycles uint32) uint32   { return OpWait<<12 | cycles&0xFFF }

type Toy struct{}

func (Toy) Name() string           { return "toy" }
func (Toy) RegisterCount() int     { return 4 }
func (Toy) Reset(*machine.Machine) {}

func (Toy) Fetch(m *machine.Machine) uint32 {
	word := m.Memory.Read(m.PC)
	m.PC = (m.PC + 1) & 0xFFFF

	return word
}

func (Toy) Decode(word uint32) (machine.Instruction, error) {
	switch word >> 12 {
	case OpHalt:
		return halt{}, nil
	case OpAddi:
		return addi{reg: word >> 8 & 3, imm: word & 0xFF}, nil
	case OpJmp:
		return jmp{addr: word & 0xFFF}, nil
	case OpWait:
		return wait{cycles: uint64(word & 0xFFF)}, nil
	}

	return nil, fmt.Errorf("illegal instruction 0x%04X", word)
}

type halt struct{}

func (halt) Execute(m *machine.Machine) error {
	m.Halt()
	return nil
}

type addi struct{ reg, imm uint32 }

func (i addi) Execute(m *machine.Machine) error {
	m.Regs[i.reg] = (m.Regs[i.reg] + i.imm) & 0xFFFF
	return nil
}

type jmp struct{ addr uint32 }

func (i jmp) Execute(m *machine.Machine) error {
	m.PC = i.addr
	return nil
}

type wait struct{ cycles uint64 }

func (wait) Execute(*machine.Machine) error { return nil }
func (i wait) Cycles() uint64               { return i.cycles }
