package runner_test

import (
	"errors"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/machine"
	mt "github.com/dmytro-mar/project-competition/internal/machine/machinetest"
	"github.com/dmytro-mar/project-competition/internal/runner"
)

func newConfigurableHarness(t *testing.T, hook func(*machine.Machine, runner.Configure) error) *harness {
	t.Helper()

	h := &harness{t: t, now: epoch}
	h.m = machine.New(mt.Toy{}, machine.NewMemory16(0x100))
	h.r = runner.New(h.m, runner.Hooks{Configure: hook}, func(s runner.Snapshot) {
		h.snapshots = append(h.snapshots, s)
	})

	return h
}

func TestConfigureCapsTheClock(t *testing.T) {
	var got runner.Configure

	h := newConfigurableHarness(t, func(_ *machine.Machine, c runner.Configure) error {
		got = c
		return nil
	})

	h.do(runner.SetClock{Hz: 0})

	want := runner.Configure{ClockLimitHz: 1000, MemoryWords: 4096, Display: "mono"}
	h.do(want)

	if got != want {
		t.Fatalf("hook got %+v, want %+v", got, want)
	}

	if h.m.ClockHz != 1000 {
		t.Fatalf("unlimited clock became %d Hz, want the CPU's 1000", h.m.ClockHz)
	}

	for _, tc := range []struct{ asked, want uint64 }{{10, 10}, {1000, 1000}, {5000, 1000}, {0, 1000}} {
		h.do(runner.SetClock{Hz: tc.asked})

		if h.m.ClockHz != tc.want {
			t.Errorf("asked for %d Hz, got %d, want %d", tc.asked, h.m.ClockHz, tc.want)
		}
	}

	h.do(runner.Configure{ClockLimitHz: 100})

	if h.m.ClockHz != 100 {
		t.Fatalf("a slower CPU left the clock at %d Hz", h.m.ClockHz)
	}
}

func TestConfigureKeepsTheOldBuildWhenTheHookFails(t *testing.T) {
	h := newConfigurableHarness(t, func(*machine.Machine, runner.Configure) error {
		return errors.New("no such display")
	})

	if err := h.r.Do(runner.Configure{ClockLimitHz: 10, Display: "3d"}); err == nil {
		t.Fatal("a failing hook was accepted")
	}

	h.do(runner.SetClock{Hz: 5000})

	if h.m.ClockHz != 5000 {
		t.Fatalf("clock = %d Hz, want no cap after the failed install", h.m.ClockHz)
	}
}

func TestConfigureNeedsAHook(t *testing.T) {
	h := newConfigurableHarness(t, nil)

	if err := h.r.Do(runner.Configure{ClockLimitHz: 10}); err == nil {
		t.Fatal("configuring a machine without parts succeeded")
	}
}
