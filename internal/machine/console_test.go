package machine_test

import (
	"strings"
	"testing"
	"time"

	"github.com/dmytro-mar/project-competition/internal/machine"
	mt "github.com/dmytro-mar/project-competition/internal/machine/machinetest"
)

func TestConsoleKeysAreReadInOrder(t *testing.T) {
	var c machine.Console

	if c.KeyReady() || c.ReadKey() != 0 {
		t.Fatal("empty console reports a key")
	}

	if err := c.Type("ab"); err != nil {
		t.Fatal(err)
	}

	if !c.KeyReady() || c.ReadKey() != 'a' || c.ReadKey() != 'b' || c.KeyReady() {
		t.Fatal("keys not read in typed order")
	}
}

func TestConsoleRejectsInputPastLimit(t *testing.T) {
	var c machine.Console

	if err := c.Type(strings.Repeat("k", machine.MaxInput)); err != nil {
		t.Fatal(err)
	}

	if err := c.Type("k"); err == nil {
		t.Fatal("typing past the limit succeeded")
	}
}

func TestConsoleOutputIsTakenOnce(t *testing.T) {
	var c machine.Console

	c.Print('h')
	c.Print('i')

	if got := c.TakeOutput(); got != "hi" {
		t.Fatalf("output = %q, want \"hi\"", got)
	}

	if got := c.TakeOutput(); got != "" {
		t.Fatalf("output = %q after taking it, want empty", got)
	}
}

func TestConsoleKeepsNewestOutputWhenFull(t *testing.T) {
	var c machine.Console

	for i := range machine.MaxOutput + 10 {
		c.Print(byte('a' + i%26))
	}

	out := c.TakeOutput()
	if len(out) > machine.MaxOutput || out[len(out)-1] != byte('a'+(machine.MaxOutput+9)%26) {
		t.Fatalf("got %d bytes ending in %q, want at most %d ending with the last printed", len(out), out[len(out)-1], machine.MaxOutput)
	}
}

func TestTypingEndsWait(t *testing.T) {
	var c machine.Console

	c.Wait()

	if err := c.Type(""); err != nil || !c.Waiting() {
		t.Fatal("typing nothing ended the wait")
	}

	if err := c.Type("k"); err != nil || c.Waiting() {
		t.Fatal("typing a key did not end the wait")
	}
}

func TestRunAndAdvanceStopWhileWaitingForKey(t *testing.T) {
	m := newToy(t, mt.Key(), mt.Halt())

	if n, _ := m.Run(100); n != 1 || !m.Console.Waiting() {
		t.Fatalf("ran %d steps, waiting=%v; want 1 step, then waiting", n, m.Console.Waiting())
	}

	m.ClockHz = 1000
	if cycles, _ := m.Advance(50 * time.Millisecond); cycles != 0 {
		t.Fatalf("advanced %d cycles while waiting, want 0", cycles)
	}

	if err := m.Console.Type("k"); err != nil {
		t.Fatal(err)
	}

	if cycles, _ := m.Advance(2 * time.Millisecond); cycles != 2 || !m.Halted || m.Regs[0] != 'k' {
		t.Fatalf("after a key: %d cycles halted=%v R0=%d, want 2 cycles, halted, R0='k'", cycles, m.Halted, m.Regs[0])
	}
}

func TestResetClearsConsole(t *testing.T) {
	m := newToy(t)
	m.Console.Print('x')

	if err := m.Console.Type("k"); err != nil {
		t.Fatal(err)
	}

	m.Reset()

	if m.Console.KeyReady() || m.Console.TakeOutput() != "" {
		t.Fatal("reset left console input or output behind")
	}
}
