package lc3

import (
	"errors"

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
	return NewWithDisplay(true)
}

// NewWithDisplay builds a machine whose display can draw pixels or, for cheaper models, only text.
func NewWithDisplay(graphics bool) *machine.Machine {
	b := &bus{ram: machine.NewMemory16(MemoryWords), graphics: graphics}
	m := machine.New(CPU{}, b)
	b.m = m

	return m
}

func (CPU) Name() string       { return "lc3" }
func (CPU) RegisterCount() int { return 8 }

func (CPU) Reset(m *machine.Machine) {
	m.PC = ResetPC
	m.Status = FlagZ

	if b, ok := m.Memory.(*bus); ok {
		b.polled = false
		b.drawn = false

		b.ram.Write(OVCR, 0)

		for i := range OverlayCols * OverlayRows {
			b.ram.Write(OverlayStart+uint32(i), 0)
		}
	}
}

func (CPU) Fetch(m *machine.Machine) uint32 {
	word := m.Memory.Read(m.PC)
	m.PC = wrap(m.PC + 1)

	return word
}

// Every instruction costs one cycle until CPU tiers with different timings exist.
func (CPU) Cycles(uint32) uint64 { return 1 }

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
