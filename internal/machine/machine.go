package machine

import (
	"errors"
	"fmt"
)

var ErrHalted = errors.New("machine is halted")

type Instruction interface {
	Execute(m *Machine) error
}

type ISA interface {
	Name() string
	RegisterCount() int
	Reset(m *Machine)
	Fetch(m *Machine) uint32
	Decode(word uint32) (Instruction, error)
}

type Machine struct {
	ISA    ISA
	Memory Memory
	Regs   []uint32
	PC     uint32
	Status uint32
	Halted bool
	Err    error
	Steps  uint64
	Cycles uint64

	ClockHz uint64
	credit  int64
}

func New(isa ISA, mem Memory) *Machine {
	m := &Machine{ISA: isa, Memory: mem}
	m.Reset()

	return m
}

// Reset leaves memory untouched so the loaded program can be re-run from the start.
func (m *Machine) Reset() {
	m.Regs = make([]uint32, m.ISA.RegisterCount())
	m.PC = 0
	m.Status = 0
	m.Halted = false
	m.Err = nil
	m.Steps = 0
	m.Cycles = 0
	m.credit = 0
	m.ISA.Reset(m)
}

func (m *Machine) Halt() {
	m.Halted = true
}

func (m *Machine) Load(origin uint32, words []uint32) error {
	if uint64(origin)+uint64(len(words)) > uint64(m.Memory.Size()) {
		return fmt.Errorf("program of %d words at 0x%X does not fit in %d words of memory", len(words), origin, m.Memory.Size())
	}

	for i, w := range words {
		m.Memory.Write(origin+uint32(i), w)
	}

	return nil
}

func (m *Machine) Step() error {
	if m.Halted {
		return ErrHalted
	}

	word := m.ISA.Fetch(m)
	inst, err := m.ISA.Decode(word)

	cycles := uint64(1)
	if err == nil {
		cycles = cost(inst)
		err = inst.Execute(m)
	}

	m.Cycles += cycles
	m.Steps++

	if err != nil {
		m.Err = err
		m.Halted = true

		return err
	}

	return nil
}

// Run is bounded so a looping program cannot freeze the browser tab; callers resume with another Run.
func (m *Machine) Run(maxSteps int) (int, error) {
	n := 0
	for n < maxSteps && !m.Halted {
		if err := m.Step(); err != nil {
			return n, err
		}

		n++
	}

	return n, nil
}
