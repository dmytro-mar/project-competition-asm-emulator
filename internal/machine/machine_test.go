package machine_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/machine"
	mt "github.com/dmytro-mar/project-competition/internal/machine/machinetest"
)

func newToy(t *testing.T, program ...uint32) *machine.Machine {
	t.Helper()

	m := machine.New(mt.Toy{}, machine.NewMemory16(0x100))
	if err := m.Load(0, program); err != nil {
		t.Fatal(err)
	}

	return m
}

func TestStepExecutesAndAdvancesPC(t *testing.T) {
	m := newToy(t, mt.Addi(1, 5), mt.Halt())

	if err := m.Step(); err != nil {
		t.Fatal(err)
	}

	if m.Regs[1] != 5 || m.PC != 1 || m.Steps != 1 {
		t.Fatalf("got r1=%d pc=%d steps=%d, want 5, 1, 1", m.Regs[1], m.PC, m.Steps)
	}
}

func TestRunStopsAtHalt(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Addi(0, 2), mt.Halt(), mt.Addi(0, 100))

	n, err := m.Run(100)
	if err != nil {
		t.Fatal(err)
	}

	if n != 3 || !m.Halted || m.Regs[0] != 3 {
		t.Fatalf("got n=%d halted=%v r0=%d, want 3, true, 3", n, m.Halted, m.Regs[0])
	}
}

func TestRunRespectsStepLimit(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Jmp(0))

	n, err := m.Run(10)
	if err != nil {
		t.Fatal(err)
	}

	if n != 10 || m.Halted || m.Regs[0] != 5 {
		t.Fatalf("got n=%d halted=%v r0=%d, want 10, false, 5", n, m.Halted, m.Regs[0])
	}
}

func TestStepAfterHaltFails(t *testing.T) {
	m := newToy(t, mt.Halt())
	if err := m.Step(); err != nil {
		t.Fatal(err)
	}

	if err := m.Step(); !errors.Is(err, machine.ErrHalted) {
		t.Fatalf("got %v, want ErrHalted", err)
	}

	if m.Err != nil {
		t.Fatalf("stepping a halted machine must not record an error, got %v", m.Err)
	}
}

func TestIllegalInstructionHaltsWithError(t *testing.T) {
	m := newToy(t, 0xF000)

	if err := m.Step(); err == nil {
		t.Fatal("expected an error")
	}

	if !m.Halted || m.Err == nil {
		t.Fatalf("got halted=%v err=%v, want halted with error", m.Halted, m.Err)
	}
}

func TestResetClearsCPUStateButKeepsMemory(t *testing.T) {
	m := newToy(t, mt.Addi(2, 7), mt.Halt())
	if _, err := m.Run(10); err != nil {
		t.Fatal(err)
	}

	m.Reset()

	if m.PC != 0 || m.Regs[2] != 0 || m.Halted || m.Steps != 0 || m.Err != nil {
		t.Fatalf("CPU state not cleared: %+v", m.State())
	}

	if m.Memory.Read(0) != mt.Addi(2, 7) {
		t.Fatal("reset must keep the loaded program")
	}
}

func TestStartAtReplacesResetAddress(t *testing.T) {
	m := newToy(t, mt.Halt())
	m.StartAt(0x20)

	if m.PC != 0 {
		t.Fatalf("PC = x%X before reset, want it unchanged at x0", m.PC)
	}

	m.Reset()

	if m.PC != 0x20 {
		t.Fatalf("PC = x%X after reset, want x20", m.PC)
	}
}

func TestLoadRejectsProgramPastEndOfMemory(t *testing.T) {
	m := machine.New(mt.Toy{}, machine.NewMemory16(4))

	if err := m.Load(2, []uint32{1, 2, 3}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestMemoryPastInstalledSizeReadsZeroAndIgnoresWrites(t *testing.T) {
	mem := machine.NewMemory16(4)

	mem.Write(10, 0xBEEF)

	if got := mem.Read(10); got != 0 {
		t.Fatalf("got 0x%X, want 0", got)
	}
}

func TestMemory16TruncatesToSixteenBits(t *testing.T) {
	mem := machine.NewMemory16(4)

	mem.Write(1, 0x12345)

	if got := mem.Read(1); got != 0x2345 {
		t.Fatalf("got 0x%X, want 0x2345", got)
	}
}

func TestStateJSON(t *testing.T) {
	m := newToy(t, mt.Addi(3, 9), 0xF000)
	if _, err := m.Run(10); err == nil {
		t.Fatal("want illegal instruction error")
	}

	data, err := json.Marshal(m.State())
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	want := map[string]any{
		"isa":        "toy",
		"pc":         2.0,
		"regs":       []any{0.0, 0.0, 0.0, 9.0},
		"status":     0.0,
		"halted":     true,
		"waiting":    false,
		"breakpoint": false,
		"error":      "illegal instruction 0xF000",
		"steps":      2.0,
		"cycles":     2.0,
		"clockHz":    0.0,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %s", data)
	}
}

func TestStateIsACopy(t *testing.T) {
	m := newToy(t, mt.Halt())
	s := m.State()

	s.Regs[0] = 42

	if m.Regs[0] != 0 {
		t.Fatal("mutating a snapshot changed the machine")
	}
}

func TestReadRange(t *testing.T) {
	m := newToy(t, 1, 2, 3)

	if got := m.ReadRange(1, 3); !reflect.DeepEqual(got, []uint32{2, 3, 0}) {
		t.Fatalf("got %v", got)
	}
}
