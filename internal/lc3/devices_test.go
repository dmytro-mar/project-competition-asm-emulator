package lc3_test

import (
	"strings"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/machine"
)

// device runs one instruction that reaches addr through a pointer at x3001, the way programs
// address device registers that are out of PC-relative range.
func device(t *testing.T, m *machine.Machine, instr, addr uint32) {
	t.Helper()

	m.PC = lc3.ResetPC
	m.Memory.Write(lc3.ResetPC, instr)
	m.Memory.Write(lc3.ResetPC+1, addr)

	if err := m.Step(); err != nil {
		t.Fatal(err)
	}
}

func TestKeyboardStatusShowsWaitingKey(t *testing.T) {
	m := lc3.New()

	device(t, m, ldi(0, 0), lc3.KBSR)

	if m.Regs[0] != 0 {
		t.Fatalf("KBSR = x%04X with no key, want x0000", m.Regs[0])
	}

	if err := m.Console.Type("k"); err != nil {
		t.Fatal(err)
	}

	device(t, m, ldi(0, 0), lc3.KBSR)

	if m.Regs[0] != 0x8000 {
		t.Fatalf("KBSR = x%04X with a key waiting, want x8000", m.Regs[0])
	}
}

func TestKeyboardDataTakesKey(t *testing.T) {
	m := lc3.New()
	if err := m.Console.Type("k"); err != nil {
		t.Fatal(err)
	}

	device(t, m, ldi(0, 0), lc3.KBDR)

	if m.Regs[0] != 'k' || m.Console.KeyReady() {
		t.Fatalf("KBDR = x%04X, key still waiting = %v; want 'k' taken", m.Regs[0], m.Console.KeyReady())
	}
}

// The memory view reads through ReadRange while a program runs; looking at the keyboard
// registers must neither take a key nor count as the program polling for one.
func TestReadRangeLeavesKeyboardAlone(t *testing.T) {
	m := lc3.New()

	if got := m.ReadRange(lc3.KBSR, 3); got[0] != 0 || got[2] != 0 {
		t.Fatalf("KBSR, KBDR with no key = x%04X, x%04X; want x0000, x0000", got[0], got[2])
	}

	m.ReadRange(lc3.KBSR, 3)
	device(t, m, ldi(0, 0), lc3.KBSR)

	if m.Console.Waiting() {
		t.Fatal("the program waits for a key after one poll of its own")
	}

	if err := m.Console.Type("xy"); err != nil {
		t.Fatal(err)
	}

	if got := m.ReadRange(lc3.KBSR, 3); got[0] != 0x8000 || got[2] != 'x' {
		t.Fatalf("KBSR, KBDR with keys waiting = x%04X, x%04X; want x8000, 'x'", got[0], got[2])
	}

	device(t, m, ldi(0, 0), lc3.KBDR)
	device(t, m, ldi(1, 0), lc3.KBDR)

	if m.Regs[0] != 'x' || m.Regs[1] != 'y' {
		t.Fatalf("the program read %q, %q; want 'x', 'y'", rune(m.Regs[0]), rune(m.Regs[1]))
	}
}

func TestDisplayIsReadyAndPrints(t *testing.T) {
	m := lc3.New()

	device(t, m, ldi(0, 0), lc3.DSR)

	if m.Regs[0] != 0x8000 {
		t.Fatalf("DSR = x%04X, want x8000", m.Regs[0])
	}

	m.Regs[1] = 'A'

	device(t, m, sti(1, 0), lc3.DDR)

	if got := m.Console.TakeOutput(); got != "A" {
		t.Fatalf("output = %q, want \"A\"", got)
	}
}

func TestClearingClockHaltsWithoutError(t *testing.T) {
	m := lc3.New()

	device(t, m, ldi(0, 0), lc3.MCR)

	if m.Regs[0] != 0x8000 || m.Halted {
		t.Fatalf("MCR = x%04X halted=%v, want x8000 and running", m.Regs[0], m.Halted)
	}

	m.Regs[1] = 0x7FFF

	device(t, m, sti(1, 0), lc3.MCR)

	if !m.Halted || m.Err != nil {
		t.Fatalf("halted=%v err=%v, want halted without error", m.Halted, m.Err)
	}
}

func TestDeviceWritesDoNotReachRAM(t *testing.T) {
	m := lc3.New()
	m.Regs[1] = 0x1234

	for _, addr := range []uint32{lc3.KBSR, lc3.KBDR, lc3.DSR, lc3.DDR} {
		device(t, m, sti(1, 0), addr)
		device(t, m, ldi(0, 0), addr)

		if m.Regs[0] == 0x1234 {
			t.Fatalf("x%04X: write was stored like RAM", addr)
		}
	}
}

func TestProgramsCannotLoadOverDevices(t *testing.T) {
	m := lc3.New()

	if err := m.Load(lc3.DDR, []uint32{'x'}); err == nil {
		t.Fatal("a program loaded over DDR")
	}

	if err := m.Load(lc3.MCR, []uint32{0}); err == nil {
		t.Fatal("a program loaded over MCR")
	}

	if m.Halted || m.Console.TakeOutput() != "" {
		t.Fatalf("halted=%v after refused loads over MCR and DDR, want no device effect", m.Halted)
	}
}

func TestAddressesNextToDevicesAreRAM(t *testing.T) {
	m := lc3.New()
	m.Regs[1] = 0x1234

	device(t, m, sti(1, 0), lc3.KBSR+1)
	device(t, m, ldi(0, 0), lc3.KBSR+1)

	if m.Regs[0] != 0x1234 {
		t.Fatalf("xFE01 = x%04X, want x1234", m.Regs[0])
	}
}

func TestDisplayReportsDrawingSinceReset(t *testing.T) {
	m := lc3.New()

	device(t, m, ldi(0, 0), lc3.VDSR)

	if m.Regs[0] != lc3.DisplayGraphics {
		t.Fatalf("VDSR = x%04X before drawing, want x%04X", m.Regs[0], lc3.DisplayGraphics)
	}

	m.Regs[1] = 0x7FFF
	device(t, m, sti(1, 0), lc3.VideoStart+5)
	device(t, m, ldi(0, 0), lc3.VDSR)

	if m.Regs[0] != lc3.DisplayGraphics|lc3.DisplayDrawn {
		t.Fatalf("VDSR = x%04X after drawing, want x%04X", m.Regs[0], lc3.DisplayGraphics|lc3.DisplayDrawn)
	}

	m.Reset()
	device(t, m, ldi(0, 0), lc3.VDSR)

	if m.Regs[0] != lc3.DisplayGraphics {
		t.Fatalf("VDSR = x%04X after reset, want x%04X", m.Regs[0], lc3.DisplayGraphics)
	}
}

func TestTextOnlyDisplayNeverReportsDrawing(t *testing.T) {
	m := lc3.New()
	lc3.SetDisplay(m, lc3.TextDisplay)

	m.Regs[1] = 0x7FFF
	device(t, m, sti(1, 0), lc3.VideoStart)
	device(t, m, ldi(0, 0), lc3.VDSR)

	if m.Regs[0] != 0 {
		t.Fatalf("VDSR = x%04X, want x0000", m.Regs[0])
	}
}

func TestTakingAKeyHidesThePopup(t *testing.T) {
	for _, tc := range []struct {
		control, want uint32
	}{
		{lc3.OverlayShown | lc3.OverlayKeyHide, lc3.OverlayKeyHide},
		{lc3.OverlayShown, lc3.OverlayShown},
	} {
		m := lc3.New()
		m.Memory.Write(lc3.OVCR, tc.control)

		device(t, m, ldi(0, 0), lc3.KBDR)

		if got := m.Memory.Read(lc3.OVCR); got != tc.control {
			t.Fatalf("OVCR = x%04X after reading no key, want it unchanged", got)
		}

		if err := m.Console.Type("k"); err != nil {
			t.Fatal(err)
		}

		device(t, m, ldi(0, 0), lc3.KBDR)

		if got := m.Memory.Read(lc3.OVCR); got != tc.want {
			t.Fatalf("OVCR x%04X became x%04X after a key, want x%04X", tc.control, got, tc.want)
		}
	}
}

func TestComposeDrawsThePopupOverTheFrame(t *testing.T) {
	m := lc3.New()
	frame := make([]uint32, lc3.ScreenWidth*lc3.ScreenHeight)

	for i := range frame {
		frame[i] = 0x001F
	}

	m.Memory.Write(lc3.OverlayStart, 'I')

	lc3.ComposeScreen(m, frame)

	if frame[len(frame)-1] != 0x001F {
		t.Fatal("a hidden popup changed the frame")
	}

	m.Memory.Write(lc3.OVCR, lc3.OverlayShown)
	lc3.ComposeScreen(m, frame)

	const top = lc3.ScreenHeight - 27

	pixel := func(x, y int) uint32 { return frame[(top+y)*lc3.ScreenWidth+x] }

	for _, p := range []struct {
		x, y int
		want uint32
	}{
		{0, -1, 0x001F}, {0, 0, 0x7FFF}, {127, 26, 0x7FFF}, {1, 1, 0},
		// "I" in the first cell: a bar of three on top, the stem in the middle column.
		{4, 2, 0x7FFF}, {6, 2, 0x7FFF}, {5, 4, 0x7FFF}, {4, 4, 0}, {7, 2, 0},
	} {
		if got := pixel(p.x, p.y); got != p.want {
			t.Errorf("box pixel (%d,%d) = x%04X, want x%04X", p.x, p.y, got, p.want)
		}
	}

	if m.Memory.Read(lc3.VideoStart+(top+2)*lc3.ScreenWidth+4) != 0 {
		t.Fatal("the popup reached video memory")
	}
}

func TestResetClearsThePopup(t *testing.T) {
	m := lc3.New()
	m.Memory.Write(lc3.OVCR, lc3.OverlayShown)
	m.Memory.Write(lc3.OverlayStart+3, 'x')

	m.Reset()

	if m.Memory.Read(lc3.OVCR) != 0 || m.Memory.Read(lc3.OverlayStart+3) != 0 {
		t.Fatal("reset left the popup")
	}
}

func TestMissingRAMHaltsWithAnError(t *testing.T) {
	for _, tc := range []struct {
		name  string
		instr uint32
	}{
		{"read", ldi(0, 0)},
		{"write", sti(0, 0)},
	} {
		m := lc3.New()
		lc3.SetRAM(m, 4096)

		m.PC = lc3.ResetPC
		m.Memory.Write(lc3.ResetPC, tc.instr)
		m.Memory.Write(lc3.ResetPC+1, 0x4000)

		err := m.Step()
		if err == nil || !strings.Contains(err.Error(), "no RAM at x4000: only 4096 words (x3000-x3FFF) are installed") || !m.Halted {
			t.Fatalf("%s past the RAM: err = %v, halted = %v", tc.name, err, m.Halted)
		}
	}
}

func TestInstalledRAMOSAndDevicesStillWork(t *testing.T) {
	m := lc3.New()
	lc3.SetRAM(m, 4096)

	for _, addr := range []uint32{0x3FFF, 0x0200, lc3.VideoStart, lc3.OVCR} {
		m.Regs[1] = 7
		device(t, m, sti(1, 0), addr)
		device(t, m, ldi(0, 0), addr)

		if m.Regs[0] != 7 || m.Halted {
			t.Fatalf("x%04X: read back x%04X, halted = %v", addr, m.Regs[0], m.Halted)
		}
	}
}

func TestRunningPastTheRAMHalts(t *testing.T) {
	m := lc3.New()
	lc3.SetRAM(m, 4096)
	m.PC = 0x4000

	if err := m.Step(); err == nil || !strings.Contains(err.Error(), "no RAM at x4000") {
		t.Fatalf("fetching from missing RAM: err = %v", err)
	}

	m.Reset()

	if err := m.Step(); err != nil {
		t.Fatalf("after reset the fault is gone: %v", err)
	}
}

func TestProgramsMustFitInTheRAM(t *testing.T) {
	m := lc3.New()
	lc3.SetRAM(m, 4096)

	if err := m.Load(0x3F00, make([]uint32, 0x100)); err != nil {
		t.Fatalf("a program ending at x3FFF: %v", err)
	}

	err := m.Load(0x3F00, make([]uint32, 0x101))
	if err == nil || !strings.Contains(err.Error(), "program at x3F00-x4000 does not fit") {
		t.Fatalf("a program one word too long: err = %v", err)
	}

	lc3.SetRAM(m, 0)

	if err := m.Load(0x4000, make([]uint32, 0x100)); err != nil {
		t.Fatalf("with all RAM installed: %v", err)
	}
}

// The OS area is always there, so a program loaded into it would get memory without buying RAM.
func TestProgramsStayInUserRAM(t *testing.T) {
	m := lc3.New()
	lc3.SetRAM(m, 4096)

	for _, origin := range []uint32{0x0000, 0x1000, 0x2FFF, lc3.VideoStart} {
		err := m.Load(origin, make([]uint32, 2))
		if err == nil || !strings.Contains(err.Error(), "outside user RAM: programs load from x3000 to x3FFF") {
			t.Errorf("a program at x%04X: err = %v", origin, err)
		}
	}

	lc3.SetRAM(m, 0)

	if err := m.Load(0xBFFF, make([]uint32, 2)); err == nil || !strings.Contains(err.Error(), "x3000 to xBFFF") {
		t.Errorf("a program running into video memory: err = %v", err)
	}

	if err := lc3.LoadSystem(m, 0x0200, []uint32{0x1234}); err != nil || m.Memory.Read(0x0200) != 0x1234 {
		t.Fatalf("the OS loads below user RAM: err = %v", err)
	}
}

func TestTextDisplayHasNoVideoMemory(t *testing.T) {
	m := lc3.New()
	lc3.SetDisplay(m, lc3.TextDisplay)

	m.Regs[1] = 0x7FFF
	device(t, m, sti(1, 0), lc3.VideoStart+9)
	device(t, m, ldi(0, 0), lc3.VideoStart+9)

	if m.Regs[0] != 0 || m.Halted {
		t.Fatalf("video memory read back x%04X, halted = %v; want nothing there", m.Regs[0], m.Halted)
	}

	lc3.SetDisplay(m, lc3.ColourDisplay)
	device(t, m, ldi(0, 0), lc3.VideoStart+9)

	if m.Regs[0] != 0 {
		t.Fatal("the ignored write reached video memory")
	}
}

func TestSwitchingToTextClosesThePopup(t *testing.T) {
	m := lc3.New()
	m.Regs[1] = 1
	device(t, m, sti(1, 0), lc3.VideoStart)
	m.Memory.Write(lc3.OVCR, lc3.OverlayShown)

	lc3.SetDisplay(m, lc3.TextDisplay)
	device(t, m, ldi(0, 0), lc3.VDSR)

	if m.Regs[0] != 0 || m.Memory.Read(lc3.OVCR) != 0 {
		t.Fatalf("VDSR = x%04X, OVCR = x%04X; want no graphics and no popup", m.Regs[0], m.Memory.Read(lc3.OVCR))
	}
}

func TestMonoDisplayShowsEveryLitPixelInOneColour(t *testing.T) {
	m := lc3.New()
	lc3.SetDisplay(m, lc3.MonoDisplay)

	frame := make([]uint32, lc3.ScreenWidth*lc3.ScreenHeight)
	frame[0], frame[1], frame[2] = 0x7C00, 0x001F, 0

	m.Memory.Write(lc3.OVCR, lc3.OverlayShown)
	lc3.ComposeScreen(m, frame)

	const mono = 0x7BDE

	if frame[0] != mono || frame[1] != mono || frame[2] != 0 {
		t.Fatalf("pixels = x%04X x%04X x%04X, want x%04X x%04X 0", frame[0], frame[1], frame[2], mono, mono)
	}

	if corner := frame[(lc3.ScreenHeight-27)*lc3.ScreenWidth]; corner != mono {
		t.Fatalf("popup frame = x%04X, want the mono colour", corner)
	}
}

// The memory view can show addresses past the installed RAM while a program runs; only the
// program's own accesses there are its fault.
func TestReadingPastRAMOutsideAnInstructionIsNoFault(t *testing.T) {
	m := lc3.New()
	lc3.SetRAM(m, 4096)

	m.ReadRange(0x3FF0, 64)
	device(t, m, addImm(1, 1, 1), 0)

	if m.Halted || m.Err != nil {
		t.Fatalf("halted = %v, err = %v; want the instruction to run", m.Halted, m.Err)
	}

	m.PC = lc3.ResetPC
	m.Memory.Write(lc3.ResetPC, ldi(0, 0))
	m.Memory.Write(lc3.ResetPC+1, 0x4000)

	if err := m.Step(); err == nil || !strings.Contains(err.Error(), "no RAM at x4000") {
		t.Fatalf("err = %v, want the program's own read past RAM to fail", err)
	}
}
