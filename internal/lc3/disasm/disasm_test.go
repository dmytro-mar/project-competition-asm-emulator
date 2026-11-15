package disasm_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
	"github.com/dmytro-mar/project-competition/internal/lc3/bios"
	"github.com/dmytro-mar/project-competition/internal/lc3/disasm"
)

func TestInstruction(t *testing.T) {
	tests := map[uint32]string{
		0x1283: "ADD R1, R2, R3",
		0x12BF: "ADD R1, R2, #-1",
		0x5E2F: "AND R7, R0, #15",
		0x5030: "AND R0, R0, #-16",
		0x5283: "AND R1, R2, R3",
		0x997F: "NOT R4, R5",
		0x0FFF: "BRnzp x3000",
		0x0801: "BRn x3002",
		0x0401: "BRz x3002",
		0x0201: "BRp x3002",
		0x0A00: "BRnp x3001",
		0x0600: "BRzp x3001",
		0x0C00: "BRnz x3001",
		0xC0C0: "JMP R3",
		0xC1C0: "RET",
		0x4C00: "JSR x2C01",
		0x4BFF: "JSR x3400",
		0x4100: "JSRR R4",
		0x20FF: "LD R0, x3100",
		0x2100: "LD R0, x2F01",
		0xAC03: "LDI R6, x3004",
		0x64E0: "LDR R2, R3, #-32",
		0x64DF: "LDR R2, R3, #31",
		0xEA00: "LEA R5, x3001",
		0x3202: "ST R1, x3003",
		0xB3FE: "STI R1, x2FFF",
		0x7F85: "STR R7, R6, #5",
		0xF020: "GETC",
		0xF021: "OUT",
		0xF022: "PUTS",
		0xF023: "IN",
		0xF024: "PUTSP",
		0xF025: "HALT",
		0xF026: "DRAW_PIXEL",
		0xF0FF: "TRAP xFF",
		0xF000: "TRAP x00",
	}
	for word, want := range tests {
		if got := disasm.Instruction(0x3000, word); got != want {
			t.Errorf("x%04X: got %q, want %q", word, got, want)
		}
	}
}

// No instruction encodes to these words, so writing them as one would change them on reassembly.
func TestWordsWithoutInstructionAreFill(t *testing.T) {
	tests := map[string]uint32{
		"BR without flags":      0x0000,
		"BR without flags, off": 0x01FF,
		"ADD with stray bits":   0x1298,
		"AND with stray bits":   0x5288,
		"NOT with low bits":     0x993E,
		"JMP with dr bits":      0xC2C0,
		"JMP with low bits":     0xC0C1,
		"JSRR with stray bits":  0x4300,
		"JSRR with low bits":    0x4101,
		"RTI":                   0x8000,
		"reserved":              0xD123,
		"TRAP with stray bits":  0xF125,
	}
	for name, word := range tests {
		t.Run(name, func(t *testing.T) {
			if got := disasm.Instruction(0x3000, word); !strings.HasPrefix(got, ".FILL x") {
				t.Fatalf("x%04X: got %q, want .FILL", word, got)
			}
		})
	}
}

func TestInstructionWrapsTargets(t *testing.T) {
	if got := disasm.Instruction(0xFFFF, 0x0E01); got != "BRnzp x0001" {
		t.Fatalf("got %q, want BRnzp x0001", got)
	}
}

func TestSourceLabelsTargets(t *testing.T) {
	prog := roundTrip(t, `.ORIG x3000
LOOP    ADD R0, R0, #-1
        BRp LOOP
        LD  R1, #-100
        LEA R2, 1
        HALT
DATA    .FILL x1234
.END`, false)

	src := disasm.Source(prog.Origin, prog.Words, nil)
	for _, want := range []string{"L3000   ADD R0, R0, #-1", "BRp L3000", "LD R1, #-100", "LEA R2, L3005", "L3005   ADD R1, R0, #-12"} {
		if !strings.Contains(src, want) {
			t.Errorf("source lacks %q:\n%s", want, src)
		}
	}
}

func TestSourceUsesSymbolNames(t *testing.T) {
	prog := roundTrip(t, `.ORIG x3000
L3001   BR  NEXT
NEXT    BR  L3001
ALSO    .FILL #0
ZDUP
ADUP    .FILL #1
.END`, true)

	src := disasm.Source(prog.Origin, prog.Words, prog.Symbols)
	for _, want := range []string{"L3001   BRnzp NEXT", "NEXT    BRnzp L3001", "ALSO    .FILL x0000", "ADUP    .FILL x0001"} {
		if !strings.Contains(src, want) {
			t.Errorf("source lacks %q:\n%s", want, src)
		}
	}
}

func TestReferenceProgramsRoundTrip(t *testing.T) {
	sources, err := filepath.Glob(filepath.Join("..", "asm", "testdata", "*.asm"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("no testdata sources: %v", err)
	}

	for _, path := range sources {
		t.Run(filepath.Base(path), func(t *testing.T) {
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			roundTrip(t, string(source), true)
			roundTrip(t, string(source), false)
		})
	}
}

func TestOSRoundTrips(t *testing.T) {
	prog, err := bios.Image()
	if err != nil {
		t.Fatal(err)
	}

	checkRoundTrip(t, prog, true)
}

func roundTrip(t *testing.T, source string, withSymbols bool) asm.Program {
	t.Helper()

	prog, err := asm.Assemble(source)
	if err != nil {
		t.Fatal(err)
	}

	checkRoundTrip(t, prog, withSymbols)

	return prog
}

func checkRoundTrip(t *testing.T, prog asm.Program, withSymbols bool) {
	t.Helper()

	var symbols map[string]uint32
	if withSymbols {
		symbols = prog.Symbols
	}

	src := disasm.Source(prog.Origin, prog.Words, symbols)

	again, err := asm.Assemble(src)
	if err != nil {
		t.Fatalf("disassembly does not assemble: %v\n%s", err, src)
	}

	if again.Origin != prog.Origin || !reflect.DeepEqual(again.Words, prog.Words) {
		t.Fatalf("reassembled to different words\ngot  %04X\nwant %04X\n%s", again.Words, prog.Words, src)
	}
}
