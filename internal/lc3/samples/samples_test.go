package samples_test

import (
	"reflect"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
	"github.com/dmytro-mar/project-competition/internal/lc3/bios"
	"github.com/dmytro-mar/project-competition/internal/lc3/disasm"
	"github.com/dmytro-mar/project-competition/internal/lc3/samples"
	"github.com/dmytro-mar/project-competition/internal/machine"
)

const (
	videoStart = 0xC000
	videoEnd   = 0xFDFF
	screenW    = 128

	stepLimit = 1_000_000
)

type expectation struct {
	keys   string
	output string
}

var expected = map[string]expectation{
	"hello":     {"", "Hello, world!\n"},
	"echo":      {"abc\n", "Type something and press Enter: abc\n\n"},
	"countdown": {"", "9 8 7 6 5 4 3 2 1 0 Liftoff!\n"},
	"sum":       {"", "Sum: 118\n"},
	"factorial": {"", "5! = 120\n"},
	"drawing":   {"", "Drawn.\n"},
}

func all(t *testing.T) []samples.Sample {
	t.Helper()

	list, err := samples.All()
	if err != nil {
		t.Fatal(err)
	}

	if len(list) != len(expected) {
		t.Fatalf("%d samples, but %d have expectations", len(list), len(expected))
	}

	return list
}

func run(t *testing.T, s samples.Sample) *machine.Machine {
	t.Helper()

	want, ok := expected[s.Name]
	if !ok {
		t.Fatalf("no expectation for sample %s", s.Name)
	}

	prog, err := asm.Assemble(s.Source)
	if err != nil {
		t.Fatal(err)
	}

	m := lc3.New()
	if err := bios.Install(m); err != nil {
		t.Fatal(err)
	}

	if err := m.Load(prog.Origin, prog.Words); err != nil {
		t.Fatal(err)
	}

	m.StartAt(prog.Origin)
	m.Reset()

	if err := m.Console.Type(want.keys); err != nil {
		t.Fatal(err)
	}

	if _, err := m.Run(stepLimit); err != nil {
		t.Fatal(err)
	}

	if !m.Halted || m.Err != nil {
		t.Fatalf("halted=%v err=%v PC=x%04X after %d steps, want a clean HALT", m.Halted, m.Err, m.PC, m.Steps)
	}

	if got := m.Console.TakeOutput(); got != want.output {
		t.Fatalf("output = %q, want %q", got, want.output)
	}

	return m
}

func TestSamplesRunToCompletion(t *testing.T) {
	for _, s := range all(t) {
		t.Run(s.Name, func(t *testing.T) { run(t, s) })
	}
}

func TestSamplesRoundTripThroughDisassembler(t *testing.T) {
	for _, s := range all(t) {
		t.Run(s.Name, func(t *testing.T) {
			prog, err := asm.Assemble(s.Source)
			if err != nil {
				t.Fatal(err)
			}

			for _, symbols := range []map[string]uint32{prog.Symbols, nil} {
				again, err := asm.Assemble(disasm.Source(prog.Origin, prog.Words, symbols))
				if err != nil {
					t.Fatal(err)
				}

				if !reflect.DeepEqual(again.Words, prog.Words) {
					t.Fatalf("reassembled to %04X, want %04X", again.Words, prog.Words)
				}
			}
		})
	}
}

func TestDrawingSampleDrawsFrameAndDiagonal(t *testing.T) {
	var drawing samples.Sample

	for _, s := range all(t) {
		if s.Name == "drawing" {
			drawing = s
		}
	}

	m := run(t, drawing)

	const white, red = 0x7FFF, 0x7C00

	pixel := func(x, y uint32) uint32 { return m.Memory.Read(videoStart + y*screenW + x) }

	for _, p := range []struct{ x, y, want uint32 }{
		{0, 0, red}, {127, 0, white}, {0, 123, white}, {127, 123, white},
		{64, 0, white}, {0, 60, white}, {50, 50, red}, {123, 123, red}, {60, 30, 0},
	} {
		if got := pixel(p.x, p.y); got != p.want {
			t.Errorf("pixel (%d,%d) = x%04X, want x%04X", p.x, p.y, got, p.want)
		}
	}

	// The frame has 2*128 + 2*124 - 4 = 500 pixels, and the diagonal adds 122 that are not on it.
	lit := 0

	for addr := uint32(videoStart); addr <= videoEnd; addr++ {
		if m.Memory.Read(addr) != 0 {
			lit++
		}
	}

	if lit != 622 {
		t.Fatalf("%d pixels lit, want 622", lit)
	}
}
