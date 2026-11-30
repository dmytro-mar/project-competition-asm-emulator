package challenge

import (
	"fmt"
	"strings"

	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
	"github.com/dmytro-mar/project-competition/internal/lc3/bios"
	"github.com/dmytro-mar/project-competition/internal/machine"
)

// StepLimit is far more than any challenge needs, so a program that reaches it is stuck in a loop.
const StepLimit = 2_000_000

// Build is the part of the player's PC a check runs on. The clock is left out: checks run as fast
// as they can, so a slow CPU never fails a correct solution.
type Build struct {
	RAMWords int
	Display  lc3.Display
}

type Result struct {
	Input    string `json:"input"`
	Expected string `json:"expected"`
	Got      string `json:"got"`
	Passed   bool   `json:"passed"`
	Error    string `json:"error,omitempty"`
}

type Report struct {
	Passed bool     `json:"passed"`
	Cases  []Result `json:"cases"`
}

// Check runs source once per case, each on a fresh machine, so one case's leftovers never help or
// hurt the next. Only source that does not assemble is an error; everything else is a report.
func Check(c Challenge, source string, b Build) (Report, error) {
	prog, err := asm.Assemble(source)
	if err != nil {
		return Report{}, err
	}

	report := Report{Passed: true, Cases: make([]Result, len(c.Cases))}

	for i, tc := range c.Cases {
		r := Result{Input: tc.Input, Expected: expected(tc)}

		if c.NeedsPixels && b.Display == lc3.TextDisplay {
			r.Error = "needs a monitor with pixels: the text terminal only shows text"
		} else {
			runCase(prog, tc, b, &r)
		}

		report.Cases[i] = r
		report.Passed = report.Passed && r.Passed
	}

	return report, nil
}

func expected(tc Case) string {
	if tc.Square != nil {
		s := tc.Square
		return fmt.Sprintf("a %dx%d square of x%04X at (%d, %d), the rest black", s.Size, s.Size, s.Colour, s.X, s.Y)
	}

	return *tc.Output
}

func runCase(prog asm.Program, tc Case, b Build, r *Result) {
	m, err := boot(prog, b)
	if err != nil {
		r.Error = err.Error()
		return
	}

	if err := m.Console.Type(tc.Input); err != nil {
		r.Error = err.Error()
		return
	}

	_, _ = m.Run(StepLimit)

	// HALT ends the line itself, so whether the program printed a final newline does not matter.
	r.Got = strings.TrimRight(m.Console.TakeOutput(), "\n")

	switch {
	case m.Err != nil:
		r.Error = fmt.Sprintf("stopped with an error: %v", m.Err)
	case m.Halted:
		if tc.Square != nil {
			r.Got, r.Passed = checkSquare(m, *tc.Square)
		} else {
			r.Passed = r.Got == *tc.Output
		}
	case m.Console.Waiting():
		r.Error = "waited for another key after reading all of the input"
	default:
		r.Error = fmt.Sprintf("did not halt within %d instructions", StepLimit)
	}
}

func boot(prog asm.Program, b Build) (*machine.Machine, error) {
	m := lc3.New()
	if err := bios.Install(m); err != nil {
		return nil, err
	}

	lc3.SetRAM(m, b.RAMWords)
	lc3.SetDisplay(m, b.Display)

	if err := m.Load(prog.Origin, prog.Words); err != nil {
		return nil, err
	}

	m.StartAt(prog.Origin)
	m.Reset()

	return m, nil
}

func checkSquare(m *machine.Machine, s Square) (string, bool) {
	wrong := 0
	first := ""

	for y := range lc3.ScreenHeight {
		for x := range lc3.ScreenWidth {
			want := uint32(0)
			if x >= s.X && x < s.X+s.Size && y >= s.Y && y < s.Y+s.Size {
				want = s.Colour
			}

			got := m.Memory.Read(uint32(lc3.VideoStart + y*lc3.ScreenWidth + x))
			if got == want {
				continue
			}

			if wrong == 0 {
				first = fmt.Sprintf("pixel (%d, %d) is x%04X, want x%04X", x, y, got, want)
			}

			wrong++
		}
	}

	if wrong == 0 {
		return "the square", true
	}

	return fmt.Sprintf("%d wrong pixels; the first: %s", wrong, first), false
}
