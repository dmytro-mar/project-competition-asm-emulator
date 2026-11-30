package runner

import (
	"errors"
	"fmt"

	"github.com/dmytro-mar/project-competition/internal/machine"
)

type Command any

type Load struct {
	Origin uint32
	Words  []uint32
}

type LoadObject struct {
	Data []byte
}

type Start struct{}

type Pause struct{}

type Step struct{}

type Run struct {
	Steps int
}

type Reset struct{}

type SetClock struct {
	Hz uint64
}

type Watch struct {
	Start uint32
	Count int
}

type Input struct {
	Text string
}

// Configure installs a build of parts. The runner caps the clock itself (0 means no cap); memory
// and display are the ISA's business and go to its Configure hook.
type Configure struct {
	ClockLimitHz uint64
	MemoryWords  int
	Display      string
}

// SetBreakpoints replaces every breakpoint, so the page never has to track which ones it already sent.
type SetBreakpoints struct {
	Addresses []uint32
}

// Step and Run report execution errors through the snapshot, like a running machine does,
// so a command only fails when it could not be carried out.
func (r *Runner) apply(cmd Command) error {
	switch c := cmd.(type) {
	case Load:
		if err := r.m.Load(c.Origin, c.Words); err != nil {
			return err
		}

		r.m.StartAt(c.Origin)

	case LoadObject:
		if r.hooks.LoadObject == nil {
			return errors.New("this machine cannot load object files")
		}

		origin, err := r.hooks.LoadObject(r.m, c.Data)
		if err != nil {
			return err
		}

		r.m.StartAt(origin)

	case Start:
		if r.m.Halted {
			return machine.ErrHalted
		}

		r.m.Continue()
		r.setRunning(true)

	case Pause:
		r.setRunning(false)

	case Step:
		_ = r.m.Step()

	case Run:
		if c.Steps < 0 {
			return fmt.Errorf("steps must not be negative, got %d", c.Steps)
		}

		r.m.Continue()
		_, _ = r.m.Run(c.Steps)

	case Reset:
		r.setRunning(false)
		r.m.Reset()
		r.clearScreen()

	case SetClock:
		if c.Hz > MaxClockHz {
			return fmt.Errorf("clock speed %d Hz is above the %d Hz limit", c.Hz, MaxClockHz)
		}

		r.m.ClockHz = r.capClock(c.Hz)

	case Configure:
		if r.hooks.Configure == nil {
			return errors.New("this machine has no parts to configure")
		}

		if err := r.hooks.Configure(r.m, c); err != nil {
			return err
		}

		r.clockLimit = c.ClockLimitHz
		r.m.ClockHz = r.capClock(r.m.ClockHz)

	case Watch:
		if c.Count < 0 || c.Count > MaxWatch {
			return fmt.Errorf("watch count %d is outside 0..%d", c.Count, MaxWatch)
		}

		r.watchStart = c.Start
		r.watchCount = c.Count

	case Input:
		return r.m.Console.Type(c.Text)

	case SetBreakpoints:
		if len(c.Addresses) > MaxBreakpoints {
			return fmt.Errorf("%d breakpoints is above the %d limit", len(c.Addresses), MaxBreakpoints)
		}

		set := make(map[uint32]bool, len(c.Addresses))
		for _, addr := range c.Addresses {
			set[addr] = true
		}

		r.m.Breakpoints = set

	default:
		return fmt.Errorf("unknown command %T", cmd)
	}

	return nil
}
