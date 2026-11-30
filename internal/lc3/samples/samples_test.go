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
	"bounce":    {"xq", "Bouncing ball\nany key: close this\nq: stop\nStopped.\n"},
	"paint":     {"dddsc2xsq", "Keyboard paint\nwasd: move pen\nc: colour q: quit\nColour 1-4?\nBye.\n"},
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

func TestPaintSampleDrawsTheTrail(t *testing.T) {
	var paint samples.Sample

	for _, s := range all(t) {
		if s.Name == "paint" {
			paint = s
		}
	}

	m := run(t, paint)

	const white, red = 0x7FFF, 0x7C00

	pixel := func(x, y uint32) uint32 { return m.Memory.Read(videoStart + y*screenW + x) }

	// From (64,62): d d d s in white; "c2" repaints the pen at (67,63) red; x is ignored; s once more.
	for _, p := range []struct{ x, y, want uint32 }{
		{64, 62, white}, {65, 62, white}, {67, 62, white}, {67, 63, red}, {67, 64, red}, {68, 62, 0},
	} {
		if got := pixel(p.x, p.y); got != p.want {
			t.Errorf("pixel (%d,%d) = x%04X, want x%04X", p.x, p.y, got, p.want)
		}
	}
}

func TestBounceSampleNeverPaintsOverWalls(t *testing.T) {
	var bounce samples.Sample

	for _, s := range all(t) {
		if s.Name == "bounce" {
			bounce = s
		}
	}

	prog, err := asm.Assemble(bounce.Source)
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

	const wall, ball = 0x7FFF, 0x7FE0

	// The edges (500 pixels), the bar (160), the post (160) and the block (144).
	const wallPixels = 964

	// The ball starts on row 60 heading up, so coming back down below its highest row means it
	// bounced off the top edge. Checks come about 7 moves apart, so the top row itself may be missed.
	highest, row := uint32(60), uint32(60)

	// Long enough for the ball to reach the top edge and bounce back down.
	for range 15 {
		if _, err := m.Run(100_000); err != nil || m.Halted {
			t.Fatalf("stopped early: halted=%v err=%v", m.Halted, err)
		}

		walls, balls := 0, 0

		for addr := uint32(videoStart); addr <= videoEnd; addr++ {
			switch m.Memory.Read(addr) {
			case wall:
				walls++
			case ball:
				balls++
				row = (addr - videoStart) / screenW
				highest = min(highest, row)
			}
		}

		if walls != wallPixels || balls > 1 {
			t.Fatalf("after %d steps: %d wall pixels and %d balls, want %d and at most 1", m.Steps, walls, balls, wallPixels)
		}
	}

	if highest > 10 || row <= highest {
		t.Fatalf("ball reached row %d and is now on row %d, want it to bounce off the top edge", highest, row)
	}

	if m.Memory.Read(lc3.OVCR)&lc3.OverlayShown == 0 || m.Memory.Read(lc3.OverlayStart) != 'B' {
		t.Fatal("the help is not in a popup while the ball moves")
	}

	if err := m.Console.Type("x"); err != nil {
		t.Fatal(err)
	}

	if _, err := m.Run(100_000); err != nil || m.Halted {
		t.Fatalf("a key other than q stopped it: halted=%v err=%v", m.Halted, err)
	}

	if m.Memory.Read(lc3.OVCR)&lc3.OverlayShown != 0 {
		t.Fatal("a key did not close the help")
	}

	if err := m.Console.Type("q"); err != nil {
		t.Fatal(err)
	}

	if _, err := m.Run(stepLimit); err != nil || !m.Halted {
		t.Fatalf("a key did not stop it: halted=%v err=%v", m.Halted, err)
	}
}
