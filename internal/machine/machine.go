package machine

import (
	"errors"
	"fmt"
)

var ErrHalted = errors.New("machine is halted")

type ISA interface {
	Name() string
	RegisterCount() int
	Reset(m *Machine)
	Fetch(m *Machine) uint32
	Execute(m *Machine, word uint32) error
	Cycles(word uint32) uint64
}

type Machine struct {
	ISA     ISA
	Memory  Memory
	Console Console
	Regs    []uint32
	PC      uint32
	Status  uint32
	Halted  bool
	Err     error
	Steps   uint64
	Cycles  uint64

	ClockHz uint64
	credit  int64

	// Breakpoints are addresses that Run and Advance stop before; AtBreakpoint says they did.
	Breakpoints    map[uint32]bool
	AtBreakpoint   bool
	passBreakpoint bool

	entry    uint32
	hasEntry bool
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
	m.AtBreakpoint = false
	m.passBreakpoint = false
	m.Console.Reset()
	m.ISA.Reset(m)

	if m.hasEntry {
		m.PC = m.entry
	}
}

// StartAt replaces the ISA's reset address from the next Reset on, so a program loaded
// anywhere starts at its first word.
func (m *Machine) StartAt(addr uint32) {
	m.entry = addr
	m.hasEntry = true
}

func (m *Machine) Halt() {
	m.Halted = true
}

func (m *Machine) Load(origin uint32, words []uint32) error {
	if uint64(origin)+uint64(len(words)) > uint64(m.Memory.Size()) {
		return fmt.Errorf("program of %d words at 0x%X does not fit in %d words of memory", len(words), origin, m.Memory.Size())
	}

	if c, ok := m.Memory.(LoadChecker); ok {
		if err := c.CheckLoad(origin, len(words)); err != nil {
			return err
		}
	}

	write := m.Memory.Write
	if ram, ok := m.Memory.(RAMWriter); ok {
		write = ram.WriteRAM
	}

	for i, w := range words {
		write(origin+uint32(i), w)
	}

	return nil
}

func (m *Machine) Step() error {
	if m.Halted {
		return ErrHalted
	}

	m.AtBreakpoint = false
	m.passBreakpoint = false

	word := m.ISA.Fetch(m)
	err := m.ISA.Execute(m, word)

	m.Cycles += m.cost(word)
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
	for n < maxSteps && !m.Halted && !m.Console.Waiting() && !m.stopsHere() {
		if err := m.Step(); err != nil {
			return n, err
		}

		n++
	}

	return n, nil
}
