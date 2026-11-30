package runner_test

import (
	"slices"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/machine"
	mt "github.com/dmytro-mar/project-competition/internal/machine/machinetest"
	"github.com/dmytro-mar/project-competition/internal/runner"
)

const screenStart = 0x80

func newScreenHarness(t *testing.T) *harness {
	t.Helper()

	return newComposedScreenHarness(t, nil)
}

func newComposedScreenHarness(t *testing.T, compose func(*machine.Machine, []uint32)) *harness {
	t.Helper()

	h := &harness{t: t, now: epoch}
	h.m = machine.New(mt.Toy{}, machine.NewMemory16(0x100))
	hooks := runner.Hooks{Screen: &runner.Screen{Start: screenStart, Width: 2, Height: 2, Compose: compose}}
	h.r = runner.New(h.m, hooks, func(s runner.Snapshot) {
		h.snapshots = append(h.snapshots, s)
	})

	h.do(runner.Load{Origin: 0, Words: []uint32{mt.Addi(0, 1), mt.Jmp(0)}})

	return h
}

func TestScreenIsSentFirstAndThenOnlyWhenChanged(t *testing.T) {
	h := newScreenHarness(t)

	if got := h.last().Screen; !slices.Equal(got, []uint32{0, 0, 0, 0}) {
		t.Fatalf("first snapshot screen = %v, want the whole blank screen", got)
	}

	h.do(runner.Step{})

	if got := h.last().Screen; got != nil {
		t.Fatalf("unchanged screen was sent again: %v", got)
	}

	h.do(runner.Load{Origin: screenStart + 1, Words: []uint32{0x7C00}})

	if got := h.last().Screen; !slices.Equal(got, []uint32{0, 0x7C00, 0, 0}) {
		t.Fatalf("screen = %v, want the new pixel", got)
	}
}

func TestResetClearsScreen(t *testing.T) {
	h := newScreenHarness(t)
	h.do(runner.Load{Origin: screenStart, Words: []uint32{1, 2, 3, 4}})
	h.do(runner.Reset{})

	if got := h.last().Screen; !slices.Equal(got, []uint32{0, 0, 0, 0}) {
		t.Fatalf("screen after reset = %v, want blank", got)
	}

	if got := h.m.ReadRange(0, 2); got[0] != mt.Addi(0, 1) {
		t.Fatalf("reset cleared the program too: %v", got)
	}
}

func TestNoScreenHookSendsNoScreen(t *testing.T) {
	h := newHarness(t, loop()...)

	if got := h.last().Screen; got != nil {
		t.Fatalf("screen = %v without a screen hook", got)
	}
}

func TestComposedLayerIsPublishedButNotStored(t *testing.T) {
	// The layer shows while word 0x90 is set, like a popup the machine can switch on and off.
	h := newComposedScreenHarness(t, func(m *machine.Machine, frame []uint32) {
		if m.Memory.Read(0x90) != 0 {
			frame[3] = 0x7FFF
		}
	})

	h.do(runner.Load{Origin: 0x90, Words: []uint32{1}})

	if got := h.last().Screen; !slices.Equal(got, []uint32{0, 0, 0, 0x7FFF}) {
		t.Fatalf("screen = %v, want the layer on top", got)
	}

	if got := h.m.Memory.Read(screenStart + 3); got != 0 {
		t.Fatalf("the layer was written to video memory: x%04X", got)
	}

	h.do(runner.Load{Origin: 0x90, Words: []uint32{0}})

	if got := h.last().Screen; !slices.Equal(got, []uint32{0, 0, 0, 0}) {
		t.Fatalf("screen = %v, want the layer gone", got)
	}
}
