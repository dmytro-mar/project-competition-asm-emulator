package machine

type State struct {
	ISA        string   `json:"isa"`
	PC         uint32   `json:"pc"`
	Regs       []uint32 `json:"regs"`
	Status     uint32   `json:"status"`
	Halted     bool     `json:"halted"`
	Waiting    bool     `json:"waiting"`
	Breakpoint bool     `json:"breakpoint"`
	Error      string   `json:"error,omitempty"`
	Steps      uint64   `json:"steps"`
	Cycles     uint64   `json:"cycles"`
	ClockHz    uint64   `json:"clockHz"`
}

func (m *Machine) State() State {
	s := State{
		ISA:        m.ISA.Name(),
		PC:         m.PC,
		Regs:       append([]uint32(nil), m.Regs...),
		Status:     m.Status,
		Halted:     m.Halted,
		Waiting:    m.Console.Waiting(),
		Breakpoint: m.AtBreakpoint,
		Steps:      m.Steps,
		Cycles:     m.Cycles,
		ClockHz:    m.ClockHz,
	}
	if m.Err != nil {
		s.Error = m.Err.Error()
	}

	return s
}

// ReadRange is how the machine is looked at from outside, so it peeks where the memory can.
func (m *Machine) ReadRange(start uint32, count int) []uint32 {
	read := m.Memory.Read
	if p, ok := m.Memory.(Peeker); ok {
		read = p.Peek
	}

	words := make([]uint32, count)
	for i := range words {
		words[i] = read(start + uint32(i))
	}

	return words
}
