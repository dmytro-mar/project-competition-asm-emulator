package asm_test

import (
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
)

func FuzzAssemble(f *testing.F) {
	f.Add(sumProgram)
	f.Add(".ORIG x3000\nS .STRINGZ \"a\n\"\nBR S\n.BLKW 2\n.FILL S\n.END")
	f.Add(".ORIG xFFFF\n.BLKW 1\n")
	f.Add(".ORIG x3000\nLDR R0, R1, #-32\nTRAP xFF\nJSR #1023\n")

	f.Fuzz(func(t *testing.T, source string) {
		prog, err := asm.Assemble(source)
		if err != nil {
			return
		}

		if len(prog.Words) != len(prog.Lines) {
			t.Fatalf("%d words but %d line entries", len(prog.Words), len(prog.Lines))
		}

		if int(prog.Origin)+len(prog.Words) > 0x10000 {
			t.Fatalf("program of %d words at x%04X runs past xFFFF", len(prog.Words), prog.Origin)
		}

		for i, w := range prog.Words {
			if w > 0xFFFF {
				t.Fatalf("word %d is %X, wider than 16 bits", i, w)
			}
		}
	})
}
