package runner_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/dmytro-mar/project-competition/internal/machine"
	mt "github.com/dmytro-mar/project-competition/internal/machine/machinetest"
	"github.com/dmytro-mar/project-competition/internal/runner"
)

var epoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

type harness struct {
	t         *testing.T
	m         *machine.Machine
	r         *runner.Runner
	snapshots []runner.Snapshot
	now       time.Time
}

func newHarness(t *testing.T, program ...uint32) *harness {
	t.Helper()

	h := &harness{t: t, now: epoch}
	h.m = machine.New(mt.Toy{}, machine.NewMemory16(0x100))
	hooks := runner.Hooks{LoadObject: loadWords, Disassemble: describe}
	h.r = runner.New(h.m, hooks, func(s runner.Snapshot) {
		h.snapshots = append(h.snapshots, s)
	})

	h.do(runner.Load{Origin: 0, Words: program})

	return h
}

func (h *harness) do(cmd runner.Command) {
	h.t.Helper()

	if err := h.r.Do(cmd); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) tick(d time.Duration) {
	h.now = h.now.Add(d)
	h.r.Tick(h.now)
}

func (h *harness) last() runner.Snapshot {
	h.t.Helper()

	if len(h.snapshots) == 0 {
		h.t.Fatal("no snapshot published")
	}

	return h.snapshots[len(h.snapshots)-1]
}

// loadWords treats each byte as one word, which is enough to see that the loader is called.
func loadWords(m *machine.Machine, data []byte) (uint32, error) {
	if len(data) == 0 {
		panic("empty object file")
	}

	words := make([]uint32, len(data))
	for i, b := range data {
		words[i] = uint32(b)
	}

	return 2, m.Load(0, words)
}

func describe(addr, word uint32) string {
	return fmt.Sprintf("%X:%X", addr, word)
}

func loop() []uint32 {
	return []uint32{mt.Addi(0, 1), mt.Jmp(0)}
}

func TestCommandsPublishSnapshot(t *testing.T) {
	h := newHarness(t, mt.Addi(0, 5), mt.Halt())
	h.do(runner.Step{})

	if s := h.last(); s.State.Regs[0] != 5 || s.State.PC != 1 || s.Running {
		t.Fatalf("got %+v, want r0=5 pc=1 not running", s)
	}
}

func TestTicksDoNothingWhilePaused(t *testing.T) {
	h := newHarness(t, loop()...)
	h.do(runner.SetClock{Hz: 1_000_000})
	published := len(h.snapshots)

	h.tick(runner.TickInterval)
	h.tick(runner.TickInterval)

	if h.m.Cycles != 0 || len(h.snapshots) != published {
		t.Fatalf("paused runner ran %d cycles and published %d snapshots", h.m.Cycles, len(h.snapshots)-published)
	}
}

func TestStartRunsAtClockRate(t *testing.T) {
	h := newHarness(t, loop()...)
	h.do(runner.SetClock{Hz: 1_000_000})
	h.do(runner.Start{})

	h.tick(time.Hour)

	if h.m.Cycles != 0 {
		t.Fatalf("first tick ran %d cycles, want 0 because time before start must not count", h.m.Cycles)
	}

	h.tick(time.Millisecond)
	h.tick(time.Millisecond)

	if h.m.Cycles != 2000 {
		t.Fatalf("got %d cycles after 2ms at 1MHz, want 2000", h.m.Cycles)
	}
}

func TestPauseStopsAndDoesNotReplayPausedTime(t *testing.T) {
	h := newHarness(t, loop()...)
	h.do(runner.SetClock{Hz: 1000})
	h.do(runner.Start{})
	h.tick(0)
	h.tick(10 * time.Millisecond)

	h.do(runner.Pause{})
	h.tick(time.Second)
	h.do(runner.Start{})
	h.tick(0)
	h.tick(10 * time.Millisecond)

	if h.m.Cycles != 20 {
		t.Fatalf("got %d cycles, want 20 (10ms + 10ms at 1kHz)", h.m.Cycles)
	}

	if !h.last().Running {
		t.Fatal("snapshot says paused after restart")
	}
}

func TestUnlimitedClockRunsTimeBoundedSlices(t *testing.T) {
	h := newHarness(t, loop()...)

	clock := epoch

	runner.SetNow(h.r, func() time.Time {
		clock = clock.Add(time.Millisecond)
		return clock
	})

	h.do(runner.SetClock{Hz: 0})
	h.do(runner.Start{})
	h.tick(0)
	h.tick(runner.TickInterval)

	if h.m.Steps != 11000 {
		t.Fatalf("got %d steps, want 11 batches of 1000 within the 12ms slice", h.m.Steps)
	}
}

func TestPublishingIsThrottledWhileRunning(t *testing.T) {
	h := newHarness(t, loop()...)
	h.do(runner.SetClock{Hz: 1000})
	h.do(runner.Start{})
	h.tick(0)

	published := len(h.snapshots)
	for range 8 {
		h.tick(runner.TickInterval)
	}

	if got := len(h.snapshots) - published; got != 2 {
		t.Fatalf("published %d snapshots in 32ms, want 2", got)
	}
}

func TestHaltStopsRunningAndPublishes(t *testing.T) {
	h := newHarness(t, mt.Addi(0, 1), mt.Halt())
	h.do(runner.SetClock{Hz: 1000})
	h.do(runner.Start{})
	h.tick(0)
	h.tick(10 * time.Millisecond)

	if s := h.last(); s.Running || !s.State.Halted {
		t.Fatalf("got running=%v halted=%v, want stopped and halted", s.Running, s.State.Halted)
	}
}

func TestErrorStopsRunningAndShowsInSnapshot(t *testing.T) {
	h := newHarness(t, 0xF000)
	h.do(runner.SetClock{Hz: 1000})
	h.do(runner.Start{})
	h.tick(0)
	h.tick(time.Millisecond)

	if s := h.last(); s.Running || s.State.Error == "" {
		t.Fatalf("got running=%v error=%q, want stopped with error", s.Running, s.State.Error)
	}
}

func TestStartWhenHaltedFails(t *testing.T) {
	h := newHarness(t, mt.Halt())
	h.do(runner.Step{})

	if err := h.r.Do(runner.Start{}); !errors.Is(err, machine.ErrHalted) {
		t.Fatalf("got %v, want ErrHalted", err)
	}
}

func TestResetPauses(t *testing.T) {
	h := newHarness(t, loop()...)
	h.do(runner.Start{})
	h.do(runner.Run{Steps: 3})
	h.do(runner.Reset{})

	if s := h.last(); s.Running || s.State.Steps != 0 {
		t.Fatalf("got running=%v steps=%d, want paused at 0", s.Running, s.State.Steps)
	}
}

func TestWatchIncludesMemoryRange(t *testing.T) {
	h := newHarness(t, mt.Addi(0, 5), mt.Halt())
	h.do(runner.Watch{Start: 1, Count: 2})

	s := h.last()
	if s.MemoryStart != 1 || len(s.Memory) != 2 || s.Memory[0] != mt.Halt() {
		t.Fatalf("got start=%d memory=%v, want 2 words from 1", s.MemoryStart, s.Memory)
	}

	if want := []string{"1:0", "2:0"}; !reflect.DeepEqual(s.Disassembly, want) {
		t.Fatalf("disassembly = %q, want %q", s.Disassembly, want)
	}
}

func TestInvalidCommandsFail(t *testing.T) {
	tests := map[string]runner.Command{
		"negative run":     runner.Run{Steps: -1},
		"clock too fast":   runner.SetClock{Hz: runner.MaxClockHz + 1},
		"negative watch":   runner.Watch{Count: -1},
		"watch too large":  runner.Watch{Count: runner.MaxWatch + 1},
		"load past memory": runner.Load{Origin: 0xFF, Words: []uint32{1, 2}},
		"unknown command":  struct{}{},
	}
	for name, cmd := range tests {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			if err := h.r.Do(cmd); err == nil {
				t.Fatal("command succeeded, want error")
			}
		})
	}
}

func TestInputReachesConsole(t *testing.T) {
	h := newHarness(t)
	h.do(runner.Input{Text: "ab"})

	if a, b := h.m.Console.ReadKey(), h.m.Console.ReadKey(); a != 'a' || b != 'b' {
		t.Fatalf("read %q %q, want 'a' 'b'", a, b)
	}
}

func TestInputPastLimitFails(t *testing.T) {
	h := newHarness(t)

	if err := h.r.Do(runner.Input{Text: string(make([]byte, machine.MaxInput+1))}); err == nil {
		t.Fatal("input succeeded, want error")
	}
}

func TestOutputIsPublishedOnce(t *testing.T) {
	h := newHarness(t, mt.Out('h'), mt.Out('i'), mt.Halt())
	h.do(runner.Run{Steps: 3})

	if got := h.last().Output; got != "hi" {
		t.Fatalf("output = %q, want \"hi\"", got)
	}

	h.do(runner.Step{})

	if got := h.last().Output; got != "" {
		t.Fatalf("output = %q after nothing was printed, want empty", got)
	}
}

func TestWaitingForKeyIdlesUntilInput(t *testing.T) {
	h := newHarness(t, mt.Key(), mt.Halt())
	h.do(runner.SetClock{Hz: 0})
	h.do(runner.Start{})
	h.tick(0)
	h.tick(runner.TickInterval)

	if s := h.last(); !s.State.Waiting || s.State.Steps != 1 {
		t.Fatalf("waiting=%v steps=%d, want waiting after 1 step", s.State.Waiting, s.State.Steps)
	}

	published := len(h.snapshots)
	for range 10 {
		h.tick(runner.TickInterval)
	}

	if len(h.snapshots) != published || h.m.Steps != 1 {
		t.Fatalf("idle machine stepped to %d and published %d snapshots, want neither", h.m.Steps, len(h.snapshots)-published)
	}

	h.do(runner.Input{Text: "k"})
	h.tick(runner.TickInterval)

	if s := h.last(); !s.State.Halted || s.Running {
		t.Fatalf("halted=%v running=%v after a key, want halted and stopped", s.State.Halted, s.Running)
	}
}

func TestLoadObjectUsesInjectedLoader(t *testing.T) {
	h := newHarness(t)
	h.do(runner.LoadObject{Data: []byte{7, 9}})

	if h.m.Memory.Read(1) != 9 {
		t.Fatalf("memory[1] = %d, want 9", h.m.Memory.Read(1))
	}
}

func TestResetStartsAtLoadOrigin(t *testing.T) {
	h := newHarness(t)
	h.do(runner.Load{Origin: 0x40, Words: []uint32{mt.Halt()}})
	h.do(runner.Reset{})

	if pc := h.last().State.PC; pc != 0x40 {
		t.Fatalf("PC = x%X after reset, want x40", pc)
	}

	h.do(runner.LoadObject{Data: []byte{1}})
	h.do(runner.Reset{})

	if pc := h.last().State.PC; pc != 2 {
		t.Fatalf("PC = x%X after reset, want the loader's origin x2", pc)
	}
}

func TestLoaderPanicBecomesError(t *testing.T) {
	h := newHarness(t)

	if err := h.r.Do(runner.LoadObject{}); err == nil {
		t.Fatal("got nil, want error from panic")
	}
}

func TestLoopAppliesSubmittedCommands(t *testing.T) {
	h := newHarness(t, mt.Addi(0, 7), mt.Halt())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	defer cancel()

	go h.r.Loop(ctx, time.Hour)

	if err := h.r.Submit(runner.Step{}, func(err error) { done <- err }); err != nil {
		t.Fatal(err)
	}

	if err := <-done; err != nil {
		t.Fatal(err)
	}

	if h.m.Regs[0] != 7 {
		t.Fatalf("r0 = %d, want 7", h.m.Regs[0])
	}
}

func TestSubmitFailsWhenQueueIsFull(t *testing.T) {
	h := newHarness(t)

	var err error
	for err == nil {
		err = h.r.Submit(runner.Pause{}, func(error) {})
	}

	if !errors.Is(err, runner.ErrBusy) {
		t.Fatalf("got %v, want ErrBusy", err)
	}
}
