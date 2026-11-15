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
	OpOut  = 0x4
	OpKey  = 0x5
)

func Halt() uint32                { return OpHalt << 12 }
func Addi(reg, imm uint32) uint32 { return OpAddi<<12 | (reg&3)<<8 | imm&0xFF }
func Jmp(addr uint32) uint32      { return OpJmp<<12 | addr&0xFFF }
func Wait(cycles uint32) uint32   { return OpWait<<12 | cycles&0xFFF }
func Out(ch byte) uint32          { return OpOut<<12 | uint32(ch) }
func Key() uint32                 { return OpKey << 12 }

type Toy struct{}

func (Toy) Name() string           { return "toy" }
func (Toy) RegisterCount() int     { return 4 }
func (Toy) Reset(*machine.Machine) {}

func (Toy) Fetch(m *machine.Machine) uint32 {
	word := m.Memory.Read(m.PC)
	m.PC = (m.PC + 1) & 0xFFFF

	return word
}

func (Toy) Execute(m *machine.Machine, word uint32) error {
	switch word >> 12 {
	case OpHalt:
		m.Halt()
	case OpAddi:
		reg := word >> 8 & 3
		m.Regs[reg] = (m.Regs[reg] + word&0xFF) & 0xFFFF
	case OpJmp:
		m.PC = word & 0xFFF
	case OpWait:
		// Wait only exists to cost cycles, which Cycles reports.
	case OpOut:
		m.Console.Print(byte(word))
	case OpKey:
		// Retries itself until a key arrives, like an LC-3 program spinning on KBSR.
		if !m.Console.KeyReady() {
			m.Console.Wait()
			m.PC--

			return nil
		}

		m.Regs[0] = uint32(m.Console.ReadKey())
	default:
		return fmt.Errorf("illegal instruction 0x%04X", word)
	}

	return nil
}

func (Toy) Cycles(word uint32) uint64 {
	if word>>12 == OpWait {
		return uint64(word & 0xFFF)
	}

	return 1
}
