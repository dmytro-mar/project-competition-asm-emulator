package lc3

import "github.com/dmytro-mar/project-competition/internal/machine"

type alu struct {
	and       bool
	dr, sr1   uint32
	sr2       uint32
	immediate bool
	imm       uint32
}

func (i alu) Execute(m *machine.Machine) error {
	b := i.imm
	if !i.immediate {
		b = m.Regs[i.sr2]
	}

	if i.and {
		setReg(m, i.dr, m.Regs[i.sr1]&b)
	} else {
		setReg(m, i.dr, m.Regs[i.sr1]+b)
	}

	return nil
}

type not struct{ dr, sr uint32 }

func (i not) Execute(m *machine.Machine) error {
	setReg(m, i.dr, ^m.Regs[i.sr])
	return nil
}

type br struct{ nzp, offset uint32 }

func (i br) Execute(m *machine.Machine) error {
	if i.nzp&m.Status != 0 {
		m.PC = wrap(m.PC + i.offset)
	}

	return nil
}

type jmp struct{ base uint32 }

func (i jmp) Execute(m *machine.Machine) error {
	m.PC = m.Regs[i.base]
	return nil
}

type jsr struct{ offset uint32 }

func (i jsr) Execute(m *machine.Machine) error {
	m.Regs[R7] = m.PC
	m.PC = wrap(m.PC + i.offset)

	return nil
}

type jsrr struct{ base uint32 }

// The target is read before R7 is overwritten so that JSRR R7 jumps to the old R7,
// as the LC-3 spec requires; the jmeiners reference VM gets this case wrong.
func (i jsrr) Execute(m *machine.Machine) error {
	target := m.Regs[i.base]
	m.Regs[R7] = m.PC
	m.PC = target

	return nil
}

type ld struct{ dr, offset uint32 }

func (i ld) Execute(m *machine.Machine) error {
	setReg(m, i.dr, m.Memory.Read(wrap(m.PC+i.offset)))
	return nil
}

type ldi struct{ dr, offset uint32 }

func (i ldi) Execute(m *machine.Machine) error {
	addr := m.Memory.Read(wrap(m.PC + i.offset))
	setReg(m, i.dr, m.Memory.Read(addr))

	return nil
}

type ldr struct{ dr, base, offset uint32 }

func (i ldr) Execute(m *machine.Machine) error {
	setReg(m, i.dr, m.Memory.Read(wrap(m.Regs[i.base]+i.offset)))
	return nil
}

type lea struct{ dr, offset uint32 }

// Sets the condition flags like the jmeiners reference VM does; the 3rd-edition LC-3 spec does not.
func (i lea) Execute(m *machine.Machine) error {
	setReg(m, i.dr, m.PC+i.offset)
	return nil
}

type st struct{ sr, offset uint32 }

func (i st) Execute(m *machine.Machine) error {
	m.Memory.Write(wrap(m.PC+i.offset), m.Regs[i.sr])
	return nil
}

type sti struct{ sr, offset uint32 }

func (i sti) Execute(m *machine.Machine) error {
	m.Memory.Write(m.Memory.Read(wrap(m.PC+i.offset)), m.Regs[i.sr])
	return nil
}

type str struct{ sr, base, offset uint32 }

func (i str) Execute(m *machine.Machine) error {
	m.Memory.Write(wrap(m.Regs[i.base]+i.offset), m.Regs[i.sr])
	return nil
}

type trap struct{ vector uint32 }

func (i trap) Execute(m *machine.Machine) error {
	m.Regs[R7] = m.PC
	m.PC = m.Memory.Read(i.vector)

	return nil
}
