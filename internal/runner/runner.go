package runner

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dmytro-mar/project-competition/internal/machine"
)

const (
	// TickInterval is the idle gap between slices, the only time the worker receives messages:
	// short enough that a pause or keypress takes effect within a few milliseconds.
	TickInterval = 4 * time.Millisecond

	// PublishInterval matches a 60 Hz display; publishing every tick would flood the page.
	PublishInterval = 16 * time.Millisecond

	// UnlimitedSlice bounds how long an unlimited-speed slice may run before commands get a turn.
	UnlimitedSlice = 12 * time.Millisecond

	// Reading the time calls into JS, so the slice deadline is checked once per batch, not per step.
	unlimitedBatch = 1000

	// Watched ranges wrap around the end of the address space, as ReadRange does.
	addressMask = 0xFFFF

	MaxClockHz     = 1_000_000_000
	MaxWatch       = 1 << 16
	MaxBreakpoints = 1 << 16
	queueSize      = 64
)

var ErrBusy = errors.New("command queue is full")

type Snapshot struct {
	State       machine.State `json:"state"`
	Running     bool          `json:"running"`
	MemoryStart uint32        `json:"memoryStart"`
	Memory      []uint32      `json:"memory"`
	Disassembly []string      `json:"disassembly,omitempty"`
	Output      string        `json:"output"`
}

// Hooks are the ISA-specific parts the runner needs, injected so it depends on no ISA package.
type Hooks struct {
	// LoadObject loads an object file and returns its origin, where the program starts.
	LoadObject func(m *machine.Machine, data []byte) (uint32, error)

	// Disassemble, when set, describes each watched memory word in snapshots.
	Disassemble func(addr, word uint32) string
}

type Runner struct {
	m        *machine.Machine
	hooks    Hooks
	now      func() time.Time
	publish  func(Snapshot)
	requests chan request

	running     bool
	lastTick    time.Time
	lastPublish time.Time
	changed     bool

	watchStart uint32
	watchCount int
}

type request struct {
	cmd  Command
	done func(error)
}

func New(m *machine.Machine, hooks Hooks, publish func(Snapshot)) *Runner {
	return &Runner{
		m:        m,
		hooks:    hooks,
		now:      time.Now,
		publish:  publish,
		requests: make(chan request, queueSize),
	}
}

// Submit never blocks: it is called from JS event handlers, and blocking there would stall
// the event loop that the runner itself needs to make progress.
func (r *Runner) Submit(cmd Command, done func(error)) error {
	select {
	case r.requests <- request{cmd: cmd, done: done}:
		return nil
	default:
		return ErrBusy
	}
}

// Loop is the only place the machine is touched once it starts, so commands and slices never
// interleave. The timer is restarted only after a slice finishes: under js/wasm the browser can
// deliver messages only while every goroutine is blocked, so each slice must be followed by a
// real idle gap, or a pause would never arrive while the machine runs at unlimited speed.
func (r *Runner) Loop(ctx context.Context, interval time.Duration) {
	timer := time.NewTimer(interval)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case req := <-r.requests:
			req.done(r.Do(req.cmd))
		case <-timer.C:
			r.Tick(r.now())
			timer.Reset(interval)
		}
	}
}

func (r *Runner) Do(cmd Command) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("internal error: %v", p)
		}

		r.emit()
		r.changed = false
	}()

	return r.apply(cmd)
}

func (r *Runner) Tick(now time.Time) {
	defer func() {
		if p := recover(); p != nil {
			r.m.Err = fmt.Errorf("internal error: %v", p)
			r.m.Halt()
		}

		r.afterTick(now)
	}()

	if !r.running {
		return
	}

	// The first tick after start only sets the reference point, so time spent paused is never replayed.
	if r.lastTick.IsZero() {
		r.lastTick = now
		return
	}

	elapsed := now.Sub(r.lastTick)
	r.lastTick = now
	steps := r.m.Steps

	if r.m.ClockHz == 0 {
		r.runUnlimited()
	} else {
		_, _ = r.m.Advance(elapsed)
	}

	// A machine waiting for a key does not step, and republishing its unchanged state would only load the page.
	if r.m.Steps != steps {
		r.changed = true
	}
}

func (r *Runner) runUnlimited() {
	start := r.now()
	for !r.m.Halted && !r.m.Console.Waiting() && !r.m.AtBreakpoint && r.now().Sub(start) < UnlimitedSlice {
		_, _ = r.m.Run(unlimitedBatch)
	}
}

// A breakpoint stops the run like a halt does, and is published at once so the page shows where.
func (r *Runner) afterTick(now time.Time) {
	if r.running && (r.m.Halted || r.m.AtBreakpoint) {
		r.setRunning(false)
		r.publishNow(now)

		return
	}

	if r.changed && now.Sub(r.lastPublish) >= PublishInterval {
		r.publishNow(now)
	}
}

func (r *Runner) setRunning(running bool) {
	r.running = running
	r.lastTick = time.Time{}
}

func (r *Runner) publishNow(now time.Time) {
	r.emit()
	r.lastPublish = now
	r.changed = false
}

// Output is drained only here, so each published snapshot carries exactly the text printed since the last one.
func (r *Runner) emit() {
	s := r.Snapshot()
	s.Output = r.m.Console.TakeOutput()

	r.publish(s)
}

func (r *Runner) Snapshot() Snapshot {
	s := Snapshot{
		State:       r.m.State(),
		Running:     r.running,
		MemoryStart: r.watchStart,
		Memory:      r.m.ReadRange(r.watchStart, r.watchCount),
	}

	if r.hooks.Disassemble != nil {
		s.Disassembly = make([]string, len(s.Memory))
		for i, w := range s.Memory {
			s.Disassembly[i] = r.hooks.Disassemble((r.watchStart+uint32(i))&addressMask, w)
		}
	}

	return s
}
