package bios_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
	"github.com/dmytro-mar/project-competition/internal/lc3/bios"
	"github.com/dmytro-mar/project-competition/internal/machine"
)

const (
	videoStart = 0xC000
	videoEnd   = 0xFDFF

	// Every routine finishes in far fewer steps; reaching this means it is stuck.
	stepLimit = 100_000
)

func boot(t *testing.T, source string) (*machine.Machine, asm.Program) {
	t.Helper()

	m := lc3.New()
	if err := bios.Install(m); err != nil {
		t.Fatal(err)
	}

	prog, err := asm.Assemble(source)
	if err != nil {
		t.Fatal(err)
	}

	if err := m.Load(prog.Origin, prog.Words); err != nil {
		t.Fatal(err)
	}

	m.StartAt(prog.Origin)
	m.Reset()

	return m, prog
}

func finish(t *testing.T, m *machine.Machine) string {
	t.Helper()

	if _, err := m.Run(stepLimit); err != nil {
		t.Fatal(err)
	}

	if !m.Halted {
		t.Fatalf("still running at x%04X after %d steps", m.PC, stepLimit)
	}

	return m.Console.TakeOutput()
}

func typeKeys(t *testing.T, m *machine.Machine, keys string) {
	t.Helper()

	if err := m.Console.Type(keys); err != nil {
		t.Fatal(err)
	}
}

func TestOSFitsBelowUserMemory(t *testing.T) {
	prog, err := bios.Image()
	if err != nil {
		t.Fatal(err)
	}

	if end := prog.Origin + uint32(len(prog.Words)); prog.Origin != 0 || end > lc3.ResetPC {
		t.Fatalf("OS spans x%04X-x%04X, want it inside x0000-x2FFF", prog.Origin, end-1)
	}
}

func TestOutPrintsCharacter(t *testing.T) {
	m, _ := boot(t, `.ORIG x3000
        LD   R0, CH
        OUT
        HALT
CH      .FILL x41
.END`)

	if got := finish(t, m); got != "A\n" {
		t.Fatalf("output = %q, want \"A\\n\"", got)
	}
}

func TestPutsPrintsString(t *testing.T) {
	m, _ := boot(t, `.ORIG x3000
        LEA  R0, MSG
        PUTS
        HALT
MSG     .STRINGZ "Hello, world!"
.END`)

	if got := finish(t, m); got != "Hello, world!\n" {
		t.Fatalf("output = %q, want \"Hello, world!\\n\"", got)
	}
}

func TestPutspPrintsPackedString(t *testing.T) {
	m, _ := boot(t, `.ORIG x3000
        LEA  R0, MSG
        PUTSP
        LEA  R0, ODD
        PUTSP
        HALT
MSG     .FILL x6548     ; "He"
        .FILL x6C6C     ; "ll"
        .FILL x206F     ; "o "
        .FILL #0
ODD     .FILL x4241     ; "AB"
        .FILL x0043     ; "C", ended by the zero high byte
        .FILL x4444     ; never printed
        .FILL #0
.END`)

	if got := finish(t, m); got != "Hello ABC\n" {
		t.Fatalf("output = %q, want \"Hello ABC\\n\"", got)
	}
}

func TestGetcReturnsKeyWithoutEcho(t *testing.T) {
	m, prog := boot(t, `.ORIG x3000
        GETC
        ST   R0, KEY
        HALT
KEY     .BLKW 1
.END`)
	typeKeys(t, m, "q")

	if got := finish(t, m); got != "\n" {
		t.Fatalf("output = %q, want only HALT's newline", got)
	}

	if key := m.Memory.Read(prog.Symbols["KEY"]); key != 'q' {
		t.Fatalf("KEY = x%04X, want 'q'", key)
	}
}

func TestGetcWaitsForKey(t *testing.T) {
	m, prog := boot(t, `.ORIG x3000
        GETC
        ST   R0, KEY
        HALT
KEY     .BLKW 1
.END`)

	if _, err := m.Run(1000); err != nil {
		t.Fatal(err)
	}

	if m.Halted || m.PC >= lc3.ResetPC || !m.Console.Waiting() || m.Steps > 10 {
		t.Fatalf("halted=%v PC=x%04X waiting=%v steps=%d; want to idle inside the OS within a few steps",
			m.Halted, m.PC, m.Console.Waiting(), m.Steps)
	}

	typeKeys(t, m, "z")
	finish(t, m)

	if key := m.Memory.Read(prog.Symbols["KEY"]); key != 'z' {
		t.Fatalf("KEY = x%04X, want 'z'", key)
	}
}

// A game loop checks the keyboard once per frame and draws in between, so it must keep running.
func TestPollingBetweenWritesKeepsRunning(t *testing.T) {
	m, _ := boot(t, `.ORIG x3000
LOOP    LDI  R0, A_KBSR
        ADD  R1, R1, #1
        ST   R1, FRAME
        BRnzp LOOP
A_KBSR  .FILL xFE00
FRAME   .BLKW 1
.END`)

	if n, err := m.Run(1000); err != nil || n != 1000 || m.Console.Waiting() {
		t.Fatalf("ran %d steps, waiting=%v, err=%v; want 1000 steps without waiting", n, m.Console.Waiting(), err)
	}
}

func TestInPromptsAndEchoes(t *testing.T) {
	m, prog := boot(t, `.ORIG x3000
        IN
        ST   R0, KEY
        HALT
KEY     .BLKW 1
.END`)
	typeKeys(t, m, "x")

	if got, want := finish(t, m), "Input a character> x\n\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}

	if key := m.Memory.Read(prog.Symbols["KEY"]); key != 'x' {
		t.Fatalf("KEY = x%04X, want 'x'", key)
	}
}

func TestHaltStopsCleanly(t *testing.T) {
	m, _ := boot(t, ".ORIG x3000\nHALT\nADD R1, R1, #1\n.END")

	finish(t, m)

	if m.Err != nil || m.Regs[1] != 0 {
		t.Fatalf("err=%v R1=%d, want a clean stop before the next instruction", m.Err, m.Regs[1])
	}

	if err := m.Step(); err == nil {
		t.Fatal("step after HALT succeeded, want ErrHalted")
	}
}

func TestDrawPixel(t *testing.T) {
	m, _ := boot(t, `.ORIG x3000
        LD   R2, COLOR
        AND  R0, R0, #0
        ADD  R0, R0, #5
        AND  R1, R1, #0
        ADD  R1, R1, #3
        DRAW_PIXEL
        LD   R0, LAST_X
        LD   R1, LAST_Y
        TRAP x26
        HALT
COLOR   .FILL x7C00
LAST_X  .FILL #127
LAST_Y  .FILL #123
.END`)

	finish(t, m)

	for addr, want := range map[uint32]uint32{videoStart + 3*128 + 5: 0x7C00, videoEnd: 0x7C00} {
		if got := m.Memory.Read(addr); got != want {
			t.Fatalf("mem[x%04X] = x%04X, want x%04X", addr, got, want)
		}
	}
}

func TestDrawPixelIgnoresPointsOffScreen(t *testing.T) {
	for _, p := range [][2]int{{128, 0}, {0, 124}, {-1, 0}, {0, -1}, {1000, 1000}} {
		t.Run(fmt.Sprint(p), func(t *testing.T) {
			m, prog := boot(t, `.ORIG x3000
        LD   R0, X
        LD   R1, Y
        LD   R2, COLOR
        DRAW_PIXEL
        HALT
X       .BLKW 1
Y       .BLKW 1
COLOR   .FILL xFFFF
.END`)
			m.Memory.Write(prog.Symbols["X"], uint32(p[0])&0xFFFF)
			m.Memory.Write(prog.Symbols["Y"], uint32(p[1])&0xFFFF)

			finish(t, m)

			for addr := uint32(videoStart - 128); addr <= videoEnd+1; addr++ {
				if m.Memory.Read(addr) != 0 {
					t.Fatalf("mem[x%04X] was written", addr)
				}
			}
		})
	}
}

func TestUnusedVectorReportsAndHalts(t *testing.T) {
	for _, vector := range []int{0x00, 0x1F, 0x27, 0xFF} {
		t.Run(fmt.Sprintf("x%02X", vector), func(t *testing.T) {
			m, _ := boot(t, fmt.Sprintf(".ORIG x3000\nTRAP x%02X\nADD R1, R1, #1\n.END", vector))

			if got, want := finish(t, m), fmt.Sprintf("bad trap x%02X\n", vector); got != want {
				t.Fatalf("output = %q, want %q", got, want)
			}

			if m.Err != nil {
				t.Fatalf("err = %v, want a clean halt", m.Err)
			}
		})
	}
}

// Each routine must leave R1-R6 alone, and R0 too unless it returns a key there.
func TestTrapsKeepRegisters(t *testing.T) {
	tests := []struct {
		name    string
		vector  int
		keys    string
		keepsR0 bool
	}{
		{"OUT", lc3.TrapOUT, "", true},
		{"PUTS", lc3.TrapPUTS, "", true},
		{"PUTSP", lc3.TrapPUTSP, "", true},
		{"DRAW_PIXEL", lc3.TrapDrawPixel, "", true},
		{"GETC", lc3.TrapGETC, "k", false},
		{"IN", lc3.TrapIN, "k", false},
		{"HALT", lc3.TrapHALT, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, prog := boot(t, fmt.Sprintf(`.ORIG x3000
        TRAP x%02X
        ST   R0, SAVED
        HALT
SAVED   .BLKW 1
TEXT    .STRINGZ "ok"
.END`, tt.vector))
			typeKeys(t, m, tt.keys)

			m.Regs[0] = prog.Symbols["TEXT"]
			for r := 1; r <= 6; r++ {
				m.Regs[r] = uint32(0x1111 * r)
			}

			finish(t, m)

			for r := 1; r <= 6; r++ {
				if m.Regs[r] != uint32(0x1111*r) {
					t.Fatalf("R%d = x%04X, want x%04X", r, m.Regs[r], 0x1111*r)
				}
			}

			if saved := m.Memory.Read(prog.Symbols["SAVED"]); tt.keepsR0 && saved != prog.Symbols["TEXT"] {
				t.Fatalf("R0 = x%04X after the trap, want x%04X", saved, prog.Symbols["TEXT"])
			}
		})
	}
}

// popupLines reads the popup's text, one string per line, with trailing blanks dropped.
func popupLines(m *machine.Machine) []string {
	lines := make([]string, lc3.OverlayRows)

	for row := range lc3.OverlayRows {
		var line []byte

		for col := range lc3.OverlayCols {
			c := m.Memory.Read(lc3.OverlayStart + uint32(row*lc3.OverlayCols+col))
			if c == 0 {
				c = ' '
			}

			line = append(line, byte(c))
		}

		lines[row] = strings.TrimRight(string(line), " ")
	}

	return lines
}

func popupShown(m *machine.Machine) bool {
	return m.Memory.Read(lc3.OVCR)&lc3.OverlayShown != 0
}

// drawThen draws one pixel and then prints MSG, so the text goes into the popup.
func drawThen(msg string) string {
	return fmt.Sprintf(`.ORIG x3000
        AND  R0, R0, #0
        AND  R1, R1, #0
        AND  R2, R2, #1
        TRAP x26
        LEA  R0, MSG
        PUTS
        HALT
MSG     .STRINGZ %q
        .END`, msg)
}

func TestTextBeforeDrawingStaysOnTheTerminal(t *testing.T) {
	m, _ := boot(t, ".ORIG x3000\nLEA R0, MSG\nPUTS\nHALT\nMSG .STRINGZ \"hi\"\n.END")

	if out := finish(t, m); out != "hi\n" {
		t.Fatalf("output = %q, want %q", out, "hi\n")
	}

	if popupShown(m) || popupLines(m)[0] != "" {
		t.Fatal("a program that never drew opened a popup")
	}
}

func TestTextAfterDrawingGoesIntoThePopupAndTheLog(t *testing.T) {
	m, _ := boot(t, drawThen("Hello\nworld\n"))

	if out := finish(t, m); out != "Hello\nworld\n\n" {
		t.Fatalf("output = %q, want every character still logged", out)
	}

	if !popupShown(m) || m.Memory.Read(lc3.OVCR)&lc3.OverlayKeyHide == 0 {
		t.Fatalf("OVCR = x%04X, want the popup shown and hidden by the next key", m.Memory.Read(lc3.OVCR))
	}

	// HALT's newline and the text's own trailing ones leave no empty lines behind.
	want := []string{"Hello", "world", "", ""}
	if got := popupLines(m); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("popup = %q, want %q", got, want)
	}
}

func TestPopupWrapsAndScrolls(t *testing.T) {
	long := strings.Repeat("a", 30) + "b\n1\n2\n\n3"
	m, _ := boot(t, drawThen(long))
	finish(t, m)

	// Six lines (a full one, the wrapped b, 1, 2, a blank one and 3) keep the last four.
	want := []string{"1", "2", "", "3"}
	if got := popupLines(m); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("popup = %q, want %q", got, want)
	}
}

func TestTakingAKeyClosesThePopupAndNewTextOpensAFreshOne(t *testing.T) {
	m, _ := boot(t, `.ORIG x3000
        AND  R0, R0, #0
        AND  R1, R1, #0
        AND  R2, R2, #1
        TRAP x26
        LEA  R0, ASK
        PUTS
        GETC
        LEA  R0, BYE
        PUTS
        HALT
ASK     .STRINGZ "Key?"
BYE     .STRINGZ "Bye"
        .END`)

	if _, err := m.Run(stepLimit); err != nil {
		t.Fatal(err)
	}

	if !popupShown(m) || popupLines(m)[0] != "Key?" {
		t.Fatalf("waiting for a key: shown=%v lines=%q, want Key? on show", popupShown(m), popupLines(m))
	}

	typeKeys(t, m, "k")
	finish(t, m)

	if got := popupLines(m); !popupShown(m) || got[0] != "Bye" || got[1] != "" {
		t.Fatalf("after the key: shown=%v lines=%q, want a fresh popup saying Bye", popupShown(m), got)
	}
}

func TestTextOnlyDisplayNeverOpensAPopup(t *testing.T) {
	m := lc3.New()
	lc3.SetDisplay(m, lc3.TextDisplay)

	if err := bios.Install(m); err != nil {
		t.Fatal(err)
	}

	prog, err := asm.Assemble(drawThen("hi"))
	if err != nil {
		t.Fatal(err)
	}

	if err := m.Load(prog.Origin, prog.Words); err != nil {
		t.Fatal(err)
	}

	m.StartAt(prog.Origin)
	m.Reset()

	if out := finish(t, m); out != "hi\n" || popupShown(m) {
		t.Fatalf("output = %q, popup shown = %v; want only terminal text", out, popupShown(m))
	}
}

// A beginner's buffer pointer left at zero fills the trap table; reset must bring the OS back.
func TestResetRestoresOverwrittenOS(t *testing.T) {
	m, _ := boot(t, `.ORIG x3000
        AND R0, R0, #0
        LD R2, COUNT
FILL    STR R0, R1, #0
        ADD R1, R1, #1
        ADD R2, R2, #-1
        BRp FILL
        BR FILL
COUNT   .FILL #64
        .END`)

	_, _ = m.Run(1000)

	if m.Memory.Read(0x25) != 0 {
		t.Fatalf("setup: the HALT vector was not overwritten")
	}

	hello, err := asm.Assemble(".ORIG x3000\nLEA R0, MSG\nPUTS\nHALT\nMSG .STRINGZ \"hi\"\n.END")
	if err != nil {
		t.Fatal(err)
	}

	if err := m.Load(hello.Origin, hello.Words); err != nil {
		t.Fatal(err)
	}

	m.Reset()

	if out := finish(t, m); out != "hi\n" {
		t.Errorf("output after reset = %q, want %q", out, "hi\n")
	}
}
