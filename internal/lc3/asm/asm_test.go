package asm_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
)

const sumProgram = `; Sums a 5-element array into SUM, then loops at END.
        .ORIG x3000
        LEA   R1, ARRAY
        LD    R2, COUNT
        AND   R0, R0, #0
LOOP    LDR   R3, R1, #0
        ADD   R0, R0, R3
        ADD   R1, R1, #1
        ADD   R2, R2, #-1
        BRp   LOOP
        ST    R0, SUM
END     BRnzp END
COUNT   .FILL #5
SUM     .FILL #0
ARRAY   .FILL #3
        .FILL #7
        .FILL #-2
        .FILL #10
        .FILL #100
        .END
`

// The words of the hand-encoded demo program in web/main.js, which the CPU tests also run.
var sumWords = []uint32{
	0xE20B, 0x2408, 0x5020, 0x6640, 0x1003, 0x1261, 0x14BF, 0x03FB, 0x3002, 0x0FFF,
	5, 0, 3, 7, 0xFFFE, 10, 100,
}

func assemble(t *testing.T, source string) asm.Program {
	t.Helper()

	prog, err := asm.Assemble(source)
	if err != nil {
		t.Fatalf("assemble failed:\n%v", err)
	}

	return prog
}

func TestSumProgramMatchesHandEncoding(t *testing.T) {
	prog := assemble(t, sumProgram)

	if prog.Origin != 0x3000 || !reflect.DeepEqual(prog.Words, sumWords) {
		t.Fatalf("got origin x%04X words %04X, want x3000 %04X", prog.Origin, prog.Words, sumWords)
	}
}

func TestSumProgramRunsFromObjectFile(t *testing.T) {
	prog := assemble(t, sumProgram)
	m := lc3.New()

	if _, err := lc3.LoadObject(m, prog.Object()); err != nil {
		t.Fatal(err)
	}

	if _, err := m.Run(1000); err != nil {
		t.Fatal(err)
	}

	if got := m.Memory.Read(prog.Symbols["SUM"]); got != 118 {
		t.Fatalf("SUM = %d, want 118", got)
	}
}

func TestInstructionEncoding(t *testing.T) {
	tests := map[string]uint32{
		"ADD R1, R2, R3":     0x1283,
		"ADD R1, R2, #-1":    0x12BF,
		"add r1, r2, r3":     0x1283,
		"ADD R1 R2 R3":       0x1283,
		"AND R7, R0, #15":    0x5E2F,
		"AND R0, R0, #-16":   0x5030,
		"AND R0, R0, x0F":    0x502F,
		"NOT R4, R5":         0x997F,
		"BR #-1":             0x0FFF,
		"BRnzp #0":           0x0E00,
		"BRn #1":             0x0801,
		"BRz #1":             0x0401,
		"BRp #1":             0x0201,
		"BRnp #0":            0x0A00,
		"BRpn #0":            0x0A00,
		"BRzp #0":            0x0600,
		"BRnz #0":            0x0C00,
		"JMP R3":             0xC0C0,
		"RET":                0xC1C0,
		"JSR #-1024":         0x4C00,
		"JSR #1023":          0x4BFF,
		"JSRR R4":            0x4100,
		"LD R0, #255":        0x20FF,
		"LD R0, #-256":       0x2100,
		"LDI R6, #3":         0xAC03,
		"LDR R2, R3, #-32":   0x64E0,
		"LDR R2, R3, #31":    0x64DF,
		"LEA R5, #0":         0xEA00,
		"ST R1, #2":          0x3202,
		"STI R1, #-2":        0xB3FE,
		"STR R7, R6, #5":     0x7F85,
		"TRAP x25":           0xF025,
		"TRAP xFF":           0xF0FF,
		"GETC":               0xF020,
		"OUT":                0xF021,
		"PUTS":               0xF022,
		"IN":                 0xF023,
		"PUTSP":              0xF024,
		"HALT":               0xF025,
		"DRAW_PIXEL":         0xF026,
		"draw_pixel":         0xF026,
		".FILL x8000":        0x8000,
		".FILL #-1":          0xFFFF,
		".FILL 65535":        0xFFFF,
		".FILL #-32768":      0x8000,
		"ADD R0, R0, R0 ; x": 0x1000,
	}
	for line, want := range tests {
		t.Run(line, func(t *testing.T) {
			prog := assemble(t, ".ORIG x3000\n"+line+"\n.END")

			if len(prog.Words) != 1 || prog.Words[0] != want {
				t.Fatalf("got %04X, want %04X", prog.Words, want)
			}
		})
	}
}

func TestLabelsResolveForwardAndBackward(t *testing.T) {
	prog := assemble(t, `.ORIG x3000
BACK    ADD R0, R0, #1
        BRp FWD
        BR back
FWD     .FILL BACK
        LEA R0, fwd
EMPTY
        HALT
.END`)

	want := []uint32{0x1021, 0x0201, 0x0FFD, 0x3000, 0xE1FE, 0xF025}
	if !reflect.DeepEqual(prog.Words, want) {
		t.Fatalf("got %04X, want %04X", prog.Words, want)
	}

	symbols := map[string]uint32{"BACK": 0x3000, "FWD": 0x3003, "EMPTY": 0x3005}
	if !reflect.DeepEqual(prog.Symbols, symbols) {
		t.Fatalf("symbols = %v, want %v", prog.Symbols, symbols)
	}
}

func TestDirectives(t *testing.T) {
	prog := assemble(t, `.ORIG x4000
S   .STRINGZ "a\n\"\\"
B   .BLKW 3
E   .FILL S
.END
this line is ignored @@`)

	want := []uint32{'a', '\n', '"', '\\', 0, 0, 0, 0, 0x4000}
	if prog.Origin != 0x4000 || !reflect.DeepEqual(prog.Words, want) {
		t.Fatalf("got x%04X %04X, want x4000 %04X", prog.Origin, prog.Words, want)
	}

	if prog.Symbols["B"] != 0x4005 || prog.Symbols["E"] != 0x4008 {
		t.Fatalf("symbols = %v, want B=x4005 E=x4008", prog.Symbols)
	}
}

func TestLinesMapWordsToSource(t *testing.T) {
	prog := assemble(t, ".ORIG x3000\n\nADD R0, R0, R0\n.STRINGZ \"ab\"\n.END")

	want := []int{3, 4, 4, 4}
	if !reflect.DeepEqual(prog.Lines, want) {
		t.Fatalf("lines = %v, want %v", prog.Lines, want)
	}
}

func TestObjectFormat(t *testing.T) {
	prog := assemble(t, ".ORIG x3000\n.FILL x1234\nHALT\n.END")

	want := []byte{0x30, 0x00, 0x12, 0x34, 0xF0, 0x25}
	if got := prog.Object(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got % X, want % X", got, want)
	}
}

func TestErrorsReportLineAndReason(t *testing.T) {
	tests := []struct {
		source string
		line   int
		reason string
	}{
		{"", 1, "program is empty"},
		{"; only a comment", 1, "program is empty"},
		{"ADD R1, R1, #1", 1, "expected .ORIG"},
		{".ORIG #-5", 1, "outside 0..65535"},
		{".ORIG x3000\nADDD R1", 2, `unknown instruction "ADDD"`},
		{".ORIG x3000\nADD R1, R2", 2, "expects 3 operand(s), got 2"},
		{".ORIG x3000\nADD R1, R2, #16", 2, "does not fit in 5 bits"},
		{".ORIG x3000\nLD R8, X\nX .FILL 0", 2, "expects a register"},
		{".ORIG x3000\nBR NOWHERE", 2, "undefined label NOWHERE"},
		{".ORIG x3000\nA ADD R0, R0, R0\na .FILL 0", 3, "label a is already defined"},
		{".ORIG x3000\nLD R0, FAR\n.BLKW 300\nFAR .FILL 0", 2, "label FAR is 300 words away"},
		{".ORIG x3000\nTRAP x100", 2, "vector in x00..xFF"},
		{".ORIG x3000\n.ORIG x4000", 2, "only one .ORIG"},
		{".ORIG x3000\nRTI", 2, "RTI is not supported"},
		{".ORIG x3000\n.STRINGZ \"abc", 2, "unterminated string"},
		{".ORIG x3000\n.STRINGZ \"a\\q\"", 2, `unknown escape \q`},
		{".ORIG x3000\nADD R1, , R2, R3", 2, "unexpected comma"},
		{".ORIG x3000\nADD R1, R2, R3,", 2, "unexpected comma at end of line"},
		{".ORIG xFFFF\nADD R0, R0, R0\nADD R0, R0, R0", 3, "does not fit below xFFFF"},
		{".ORIG x3000\n.FILL x10000", 2, "does not fit in 16 bits"},
		{".ORIG x3000\nADD R1, R1, @", 2, "unexpected character '@'"},
		{".ORIG x3000\nR1 ADD R0, R0, R0", 2, "R1 is a register"},
		{".ORIG x3000\n.BLKW 0", 2, "outside 1..65536"},
		{".ORIG x3000\nLDR R0, R1, LABEL", 2, "expects a number as offset"},
		{".ORIG x3000\nBRnn #0", 2, `unknown instruction "BRnn"`},
		{".ORIG x3000\n.WORD 5", 2, "unknown directive .WORD"},
		{".ORIG x3000\nADD R0, R0, #99999999999", 2, "invalid number"},
	}
	for _, tt := range tests {
		t.Run(tt.reason, func(t *testing.T) {
			_, err := asm.Assemble(tt.source)

			var errs asm.Errors
			if !errors.As(err, &errs) || len(errs) == 0 {
				t.Fatalf("got %v, want asm.Errors", err)
			}

			if errs[0].Line != tt.line || !strings.Contains(errs[0].Message, tt.reason) {
				t.Fatalf("got %q, want line %d containing %q", errs[0].Error(), tt.line, tt.reason)
			}
		})
	}
}

func TestAllErrorsAreReported(t *testing.T) {
	_, err := asm.Assemble(".ORIG x3000\nFOO R1\nADD R0, R0, R0\nBR NOWHERE\nLD R9, #0\n.END")

	var errs asm.Errors
	if !errors.As(err, &errs) {
		t.Fatalf("got %v, want asm.Errors", err)
	}

	var lines []int
	for _, e := range errs {
		lines = append(lines, e.Line)
	}

	if !reflect.DeepEqual(lines, []int{2, 4, 5}) {
		t.Fatalf("error lines = %v, want [2 4 5]\n%v", lines, err)
	}
}
