package asm_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
)

// The .obj files were produced by lc3as from lc3tools, the reference assembler, so this test
// checks the encoding against an independent implementation rather than our reading of the spec.
func TestMatchesReferenceAssembler(t *testing.T) {
	sources, err := filepath.Glob(filepath.Join("testdata", "*.asm"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("no testdata sources: %v", err)
	}

	for _, path := range sources {
		t.Run(filepath.Base(path), func(t *testing.T) {
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			want, err := os.ReadFile(strings.TrimSuffix(path, ".asm") + ".obj")
			if err != nil {
				t.Fatal(err)
			}

			prog, err := asm.Assemble(string(source))
			if err != nil {
				t.Fatalf("assemble failed:\n%v", err)
			}

			if got := prog.Object(); !bytes.Equal(got, want) {
				t.Fatalf("object differs from lc3as\ngot  % X\nwant % X", got, want)
			}
		})
	}
}
