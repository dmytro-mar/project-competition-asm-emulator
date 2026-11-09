package runner

import (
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

// Step and Run report execution errors through the snapshot, like a running machine does,
// so a command only fails when it could not be carried out.
func (r *Runner) apply(cmd Command) error {
	switch c := cmd.(type) {
	case Load:
		return r.m.Load(c.Origin, c.Words)

	case LoadObject:
		return r.loadObject(r.m, c.Data)

	case Start:
		if r.m.Halted {
			return machine.ErrHalted
		}

		r.setRunning(true)

	case Pause:
		r.setRunning(false)

	case Step:
		_ = r.m.Step()

	case Run:
		if c.Steps < 0 {
			return fmt.Errorf("steps must not be negative, got %d", c.Steps)
		}

		_, _ = r.m.Run(c.Steps)

	case Reset:
		r.setRunning(false)
		r.m.Reset()

	case SetClock:
		if c.Hz > MaxClockHz {
			return fmt.Errorf("clock speed %d Hz is above the %d Hz limit", c.Hz, MaxClockHz)
		}

		r.m.ClockHz = c.Hz

	case Watch:
		if c.Count < 0 || c.Count > MaxWatch {
			return fmt.Errorf("watch count %d is outside 0..%d", c.Count, MaxWatch)
		}

		r.watchStart = c.Start
		r.watchCount = c.Count

	default:
		return fmt.Errorf("unknown command %T", cmd)
	}

	return nil
}
