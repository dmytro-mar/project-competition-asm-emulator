package lc3_test

import (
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

func TestLoadingOverDevicesDoesNotTriggerThem(t *testing.T) {
	m := lc3.New()

	if err := m.Load(lc3.DDR, []uint32{'x'}); err != nil {
		t.Fatal(err)
	}

	if err := m.Load(lc3.MCR, []uint32{0}); err != nil {
		t.Fatal(err)
	}

	if m.Halted || m.Console.TakeOutput() != "" {
		t.Fatalf("halted=%v after loading over MCR and DDR, want no device effect", m.Halted)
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
