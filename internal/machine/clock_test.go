package machine_test

import (
	"testing"
	"time"

	"github.com/dmytro-mar/project-competition/internal/machine"
	mt "github.com/dmytro-mar/project-competition/internal/machine/machinetest"
)

func advance(t *testing.T, m *machine.Machine, d time.Duration) uint64 {
	t.Helper()

	n, err := m.Advance(d)
	if err != nil {
		t.Fatal(err)
	}

	return n
}

func TestAdvanceRunsClockRateCycles(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Jmp(0))
	m.ClockHz = 1_000_000

	if n := advance(t, m, time.Millisecond); n != 1000 || m.Cycles != 1000 {
		t.Fatalf("got n=%d cycles=%d, want 1000", n, m.Cycles)
	}
}

func TestAdvanceCarriesFractionalCycles(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Jmp(0))
	m.ClockHz = 10

	for range 6 {
		advance(t, m, 16*time.Millisecond)
	}

	if m.Cycles != 0 {
		t.Fatalf("after 96ms at 10Hz got %d cycles, want 0", m.Cycles)
	}

	advance(t, m, 16*time.Millisecond)

	if m.Cycles != 1 {
		t.Fatalf("after 112ms at 10Hz got %d cycles, want 1", m.Cycles)
	}
}

func TestAdvancePaysOffMultiCycleOvershoot(t *testing.T) {
	m := newToy(t, mt.Wait(5), mt.Addi(0, 1), mt.Jmp(1))
	m.ClockHz = 1000

	if n := advance(t, m, time.Millisecond); n != 5 {
		t.Fatalf("got %d cycles, want the whole 5-cycle instruction", n)
	}

	if n := advance(t, m, 4*time.Millisecond); n != 0 {
		t.Fatalf("got %d cycles while in debt, want 0", n)
	}

	if n := advance(t, m, time.Millisecond); n != 1 {
		t.Fatalf("got %d cycles after paying off debt, want 1", n)
	}
}

func TestAdvanceCapsElapsedTime(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Jmp(0))
	m.ClockHz = 1000

	if n := advance(t, m, 10*time.Second); n != 100 {
		t.Fatalf("got %d cycles, want 100 (capped at 100ms)", n)
	}
}

func TestAdvanceStopsAtHalt(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Halt())
	m.ClockHz = 1000

	if n := advance(t, m, 50*time.Millisecond); n != 2 || !m.Halted {
		t.Fatalf("got n=%d halted=%v, want 2, true", n, m.Halted)
	}

	if n := advance(t, m, 50*time.Millisecond); n != 0 {
		t.Fatalf("halted machine ran %d cycles", n)
	}
}

func TestAdvanceReturnsExecutionError(t *testing.T) {
	m := newToy(t, 0xF000)
	m.ClockHz = 1000

	if _, err := m.Advance(time.Millisecond); err == nil {
		t.Fatal("expected an error")
	}
}

func TestAdvanceWithoutClockRunsNothing(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Jmp(0))

	if n := advance(t, m, time.Millisecond); n != 0 {
		t.Fatalf("got %d cycles, want 0", n)
	}
}

func TestZeroCycleInstructionCostsOneCycle(t *testing.T) {
	m := newToy(t, mt.Wait(0), mt.Jmp(0))
	m.ClockHz = 1000

	if n := advance(t, m, 10*time.Millisecond); n != 10 {
		t.Fatalf("got %d cycles, want 10", n)
	}
}

func TestResetClearsClockDebt(t *testing.T) {
	m := newToy(t, mt.Wait(5), mt.Jmp(0))
	m.ClockHz = 1000
	advance(t, m, time.Millisecond)

	m.Reset()

	if n := advance(t, m, time.Millisecond); n != 5 {
		t.Fatalf("got %d cycles, want a fresh 5-cycle instruction", n)
	}
}
