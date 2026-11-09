package lc3_test

import (
	"errors"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/machine"
)

type expect struct {
	regs   map[int]uint32
	mem    map[uint32]uint32
	pc     uint32
	status uint32
}

func TestInstructions(t *testing.T) {
	tests := []struct {
		name  string
		instr uint32
		setup func(m *machine.Machine)
		want  expect
	}{
		{
			name:  "ADD registers",
			instr: addReg(0, 1, 2),
			setup: regs(1, 3, 2, 4),
			want:  expect{regs: map[int]uint32{0: 7}, pc: 0x3001, status: lc3.FlagP},
		},
		{
			name:  "ADD negative immediate",
			instr: addImm(0, 1, -5),
			setup: regs(1, 3),
			want:  expect{regs: map[int]uint32{0: 0xFFFE}, pc: 0x3001, status: lc3.FlagN},
		},
		{
			name:  "ADD wraps to zero",
			instr: addImm(0, 1, 1),
			setup: regs(1, 0xFFFF),
			want:  expect{regs: map[int]uint32{0: 0}, pc: 0x3001, status: lc3.FlagZ},
		},
		{
			name:  "AND registers",
			instr: andReg(0, 1, 2),
			setup: regs(1, 0b1100, 2, 0b1010),
			want:  expect{regs: map[int]uint32{0: 0b1000}, pc: 0x3001, status: lc3.FlagP},
		},
		{
			name:  "AND immediate clears register",
			instr: andImm(3, 3, 0),
			setup: regs(3, 0x1234),
			want:  expect{regs: map[int]uint32{3: 0}, pc: 0x3001, status: lc3.FlagZ},
		},
		{
			name:  "AND negative immediate is sign extended",
			instr: andImm(0, 1, -1),
			setup: regs(1, 0x8001),
			want:  expect{regs: map[int]uint32{0: 0x8001}, pc: 0x3001, status: lc3.FlagN},
		},
		{
			name:  "NOT",
			instr: not(0, 1),
			setup: regs(1, 0x00FF),
			want:  expect{regs: map[int]uint32{0: 0xFF00}, pc: 0x3001, status: lc3.FlagN},
		},
		{
			name:  "BRn taken",
			instr: br(true, false, false, 2),
			setup: status(lc3.FlagN),
			want:  expect{pc: 0x3003, status: lc3.FlagN},
		},
		{
			name:  "BRn not taken on positive",
			instr: br(true, false, false, 2),
			setup: status(lc3.FlagP),
			want:  expect{pc: 0x3001, status: lc3.FlagP},
		},
		{
			name:  "BRnzp backwards",
			instr: br(true, true, true, -1),
			want:  expect{pc: 0x3000, status: lc3.FlagZ},
		},
		{
			name:  "BR without flags never branches",
			instr: br(false, false, false, 5),
			want:  expect{pc: 0x3001, status: lc3.FlagZ},
		},
		{
			name:  "JMP",
			instr: jmp(2),
			setup: regs(2, 0x4000),
			want:  expect{pc: 0x4000, status: lc3.FlagZ},
		},
		{
			name:  "RET",
			instr: jmp(7),
			setup: regs(7, 0x3456),
			want:  expect{pc: 0x3456, status: lc3.FlagZ},
		},
		{
			name:  "JSR saves return address",
			instr: jsr(0x10),
			want:  expect{regs: map[int]uint32{7: 0x3001}, pc: 0x3011, status: lc3.FlagZ},
		},
		{
			name:  "JSR backwards",
			instr: jsr(-0x400),
			want:  expect{regs: map[int]uint32{7: 0x3001}, pc: 0x2C01, status: lc3.FlagZ},
		},
		{
			name:  "JSRR",
			instr: jsrr(3),
			setup: regs(3, 0x5000),
			want:  expect{regs: map[int]uint32{7: 0x3001}, pc: 0x5000, status: lc3.FlagZ},
		},
		{
			name:  "JSRR R7 jumps to old R7",
			instr: jsrr(7),
			setup: regs(7, 0x5000),
			want:  expect{regs: map[int]uint32{7: 0x3001}, pc: 0x5000, status: lc3.FlagZ},
		},
		{
			name:  "LD",
			instr: ld(0, 2),
			setup: mem(0x3003, 0x8000),
			want:  expect{regs: map[int]uint32{0: 0x8000}, pc: 0x3001, status: lc3.FlagN},
		},
		{
			name:  "LDI",
			instr: ldi(0, 2),
			setup: mem(0x3003, 0x4000, 0x4000, 42),
			want:  expect{regs: map[int]uint32{0: 42}, pc: 0x3001, status: lc3.FlagP},
		},
		{
			name:  "LDR negative offset",
			instr: ldr(0, 1, -1),
			setup: all(regs(0, 9, 1, 0x4000), mem(0x3FFF, 0)),
			want:  expect{regs: map[int]uint32{0: 0}, pc: 0x3001, status: lc3.FlagZ},
		},
		{
			name:  "LEA sets flags",
			instr: lea(0, 5),
			want:  expect{regs: map[int]uint32{0: 0x3006}, pc: 0x3001, status: lc3.FlagP},
		},
		{
			name:  "ST keeps flags",
			instr: st(1, -2),
			setup: all(regs(1, 0xBEEF), status(lc3.FlagP)),
			want:  expect{mem: map[uint32]uint32{0x2FFF: 0xBEEF}, pc: 0x3001, status: lc3.FlagP},
		},
		{
			name:  "STI",
			instr: sti(1, 1),
			setup: all(regs(1, 7), mem(0x3002, 0x5000)),
			want:  expect{mem: map[uint32]uint32{0x5000: 7}, pc: 0x3001, status: lc3.FlagZ},
		},
		{
			name:  "STR",
			instr: str(1, 2, 31),
			setup: regs(1, 7, 2, 0x5000),
			want:  expect{mem: map[uint32]uint32{0x501F: 7}, pc: 0x3001, status: lc3.FlagZ},
		},
		{
			name:  "TRAP jumps through vector table",
			instr: trap(0x25),
			setup: mem(0x25, 0x1000),
			want:  expect{regs: map[int]uint32{7: 0x3001}, pc: 0x1000, status: lc3.FlagZ},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := lc3.New()
			m.Memory.Write(lc3.ResetPC, tt.instr)

			if tt.setup != nil {
				tt.setup(m)
			}

			if err := m.Step(); err != nil {
				t.Fatal(err)
			}

			check(t, m, tt.want)
		})
	}
}

func TestPCWrapsAroundAddressSpace(t *testing.T) {
	m := lc3.New()
	m.PC = 0xFFFF
	m.Memory.Write(0xFFFF, ld(0, -1))

	if err := m.Step(); err != nil {
		t.Fatal(err)
	}

	check(t, m, expect{regs: map[int]uint32{0: ld(0, -1)}, pc: 0x0000, status: lc3.FlagP})
}

func TestIllegalOpcodesHalt(t *testing.T) {
	for _, word := range []uint32{0x8000, 0xD000} {
		m := lc3.New()
		m.Memory.Write(lc3.ResetPC, word)

		if err := m.Step(); !errors.Is(err, lc3.ErrIllegalOpcode) {
			t.Fatalf("x%04X: got %v, want ErrIllegalOpcode", word, err)
		}

		if !m.Halted {
			t.Fatalf("x%04X: machine kept running", word)
		}
	}
}

func TestResetState(t *testing.T) {
	m := lc3.New()

	if m.PC != 0x3000 || m.Status != lc3.FlagZ || len(m.Regs) != 8 || m.Memory.Size() != 1<<16 {
		t.Fatalf("got %+v", m.State())
	}
}

func check(t *testing.T, m *machine.Machine, want expect) {
	t.Helper()

	for r, v := range want.regs {
		if m.Regs[r] != v {
			t.Errorf("R%d = x%04X, want x%04X", r, m.Regs[r], v)
		}
	}

	for addr, v := range want.mem {
		if got := m.Memory.Read(addr); got != v {
			t.Errorf("mem[x%04X] = x%04X, want x%04X", addr, got, v)
		}
	}

	if m.PC != want.pc {
		t.Errorf("PC = x%04X, want x%04X", m.PC, want.pc)
	}

	if m.Status != want.status {
		t.Errorf("flags = %03b, want %03b", m.Status, want.status)
	}
}

func regs(pairs ...uint32) func(*machine.Machine) {
	return func(m *machine.Machine) {
		for i := 0; i < len(pairs); i += 2 {
			m.Regs[pairs[i]] = pairs[i+1]
		}
	}
}

func mem(pairs ...uint32) func(*machine.Machine) {
	return func(m *machine.Machine) {
		for i := 0; i < len(pairs); i += 2 {
			m.Memory.Write(pairs[i], pairs[i+1])
		}
	}
}

func status(flags uint32) func(*machine.Machine) {
	return func(m *machine.Machine) { m.Status = flags }
}

func all(fns ...func(*machine.Machine)) func(*machine.Machine) {
	return func(m *machine.Machine) {
		for _, f := range fns {
			f(m)
		}
	}
}
