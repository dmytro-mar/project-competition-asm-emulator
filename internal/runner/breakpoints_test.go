package runner_test

import (
	"testing"
	"time"

	mt "github.com/dmytro-mar/project-competition/internal/machine/machinetest"
	"github.com/dmytro-mar/project-competition/internal/runner"
)

func countdown() []uint32 {
	return []uint32{mt.Addi(0, 1), mt.Addi(1, 1), mt.Addi(2, 1), mt.Jmp(0)}
}

func TestBreakpointPausesAndPublishes(t *testing.T) {
	for name, hz := range map[string]uint64{"clocked": 1000, "unlimited": 0} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, countdown()...)
			h.do(runner.SetClock{Hz: hz})
			h.do(runner.SetBreakpoints{Addresses: []uint32{2}})
			h.do(runner.Start{})
			h.tick(0)
			h.tick(runner.TickInterval)

			s := h.last()
			if s.Running || !s.State.Breakpoint || s.State.PC != 2 || s.State.Steps != 2 {
				t.Fatalf("got running=%v breakpoint=%v pc=%d steps=%d, want paused at 2 after 2 steps",
					s.Running, s.State.Breakpoint, s.State.PC, s.State.Steps)
			}
		})
	}
}

func TestStartFromBreakpointRunsToTheNextOne(t *testing.T) {
	h := newHarness(t, countdown()...)
	h.do(runner.SetClock{Hz: 1000})
	h.do(runner.SetBreakpoints{Addresses: []uint32{2}})
	h.do(runner.Start{})
	h.tick(0)
	h.tick(10 * time.Millisecond)

	h.do(runner.Start{})
	h.tick(0)
	h.tick(10 * time.Millisecond)

	if s := h.last(); s.Running || s.State.PC != 2 || s.State.Steps != 6 {
		t.Fatalf("got running=%v pc=%d steps=%d, want paused at 2 again after one more loop (6 steps)",
			s.Running, s.State.PC, s.State.Steps)
	}
}

func TestRunStopsAtBreakpoint(t *testing.T) {
	h := newHarness(t, countdown()...)
	h.do(runner.SetBreakpoints{Addresses: []uint32{3}})
	h.do(runner.Run{Steps: 100})

	if s := h.last(); !s.State.Breakpoint || s.State.Steps != 3 {
		t.Fatalf("got breakpoint=%v steps=%d, want stopped after 3", s.State.Breakpoint, s.State.Steps)
	}
}

func TestSetBreakpointsReplacesThem(t *testing.T) {
	h := newHarness(t, countdown()...)
	h.do(runner.SetBreakpoints{Addresses: []uint32{1}})
	h.do(runner.SetBreakpoints{Addresses: []uint32{3}})
	h.do(runner.Run{Steps: 100})

	if s := h.last(); s.State.PC != 3 {
		t.Fatalf("stopped at %d, want only the newest breakpoint at 3", s.State.PC)
	}

	h.do(runner.SetBreakpoints{})
	h.do(runner.Run{Steps: 10})

	if s := h.last(); s.State.Breakpoint || s.State.Steps != 13 {
		t.Fatalf("got breakpoint=%v steps=%d, want 10 more steps with none set", s.State.Breakpoint, s.State.Steps)
	}
}

func TestTooManyBreakpointsFail(t *testing.T) {
	h := newHarness(t)

	if err := h.r.Do(runner.SetBreakpoints{Addresses: make([]uint32, runner.MaxBreakpoints+1)}); err == nil {
		t.Fatal("command succeeded, want error")
	}
}
