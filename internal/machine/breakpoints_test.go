package machine_test

import (
	"testing"
	"time"

	mt "github.com/dmytro-mar/project-competition/internal/machine/machinetest"
)

func TestRunStopsBeforeBreakpoint(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Addi(0, 2), mt.Addi(0, 4), mt.Halt())
	m.Breakpoints = map[uint32]bool{2: true}

	n, err := m.Run(100)
	if err != nil {
		t.Fatal(err)
	}

	if n != 2 || m.PC != 2 || m.Regs[0] != 3 || !m.AtBreakpoint || !m.State().Breakpoint {
		t.Fatalf("got n=%d pc=%d r0=%d at=%v, want 2, 2, 3, true", n, m.PC, m.Regs[0], m.AtBreakpoint)
	}
}

func TestRunStaysAtBreakpointUntilContinued(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Addi(0, 2), mt.Halt())
	m.Breakpoints = map[uint32]bool{1: true}
	_, _ = m.Run(100)

	if n, _ := m.Run(100); n != 0 || m.PC != 1 {
		t.Fatalf("ran %d steps to pc=%d without Continue, want 0 at 1", n, m.PC)
	}

	m.Continue()

	if n, _ := m.Run(100); n != 2 || !m.Halted || m.AtBreakpoint {
		t.Fatalf("got n=%d halted=%v at=%v after Continue, want 2, true, false", n, m.Halted, m.AtBreakpoint)
	}
}

func TestContinueStopsAgainOnNextPass(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Jmp(0))
	m.Breakpoints = map[uint32]bool{0: true}

	m.Continue()

	if n, _ := m.Run(100); n != 0 || !m.AtBreakpoint {
		t.Fatalf("a fresh machine ran %d steps past a breakpoint on its first instruction", n)
	}

	m.Continue()

	if n, _ := m.Run(100); n != 2 || m.PC != 0 || m.Regs[0] != 1 {
		t.Fatalf("got n=%d pc=%d r0=%d, want one loop: 2, 0, 1", n, m.PC, m.Regs[0])
	}
}

func TestStepIgnoresBreakpoints(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Addi(0, 2), mt.Halt())
	m.Breakpoints = map[uint32]bool{0: true, 1: true}
	_, _ = m.Run(100)

	if err := m.Step(); err != nil {
		t.Fatal(err)
	}

	if m.PC != 1 || m.AtBreakpoint {
		t.Fatalf("got pc=%d at=%v, want 1, false", m.PC, m.AtBreakpoint)
	}
}

func TestAdvanceStopsBeforeBreakpoint(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Addi(0, 1), mt.Addi(0, 1), mt.Jmp(0))
	m.ClockHz = 1000
	m.Breakpoints = map[uint32]bool{2: true}

	if n := advance(t, m, 50*time.Millisecond); n != 2 || m.PC != 2 || !m.AtBreakpoint {
		t.Fatalf("got n=%d pc=%d at=%v, want 2, 2, true", n, m.PC, m.AtBreakpoint)
	}

	// The time left over when it stopped must not be spent in a burst after continuing.
	m.Continue()

	if n := advance(t, m, time.Millisecond); n != 1 {
		t.Fatalf("got %d cycles in 1ms after continuing, want 1", n)
	}
}

func TestResetClearsBreakpointStop(t *testing.T) {
	m := newToy(t, mt.Addi(0, 1), mt.Halt())
	m.Breakpoints = map[uint32]bool{1: true}
	_, _ = m.Run(100)

	m.Reset()

	if m.AtBreakpoint || len(m.Breakpoints) != 1 {
		t.Fatalf("got at=%v breakpoints=%v, want the stop cleared and the breakpoints kept", m.AtBreakpoint, m.Breakpoints)
	}
}
