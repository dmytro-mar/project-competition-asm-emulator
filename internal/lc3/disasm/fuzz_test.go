package disasm_test

import (
	"reflect"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
	"github.com/dmytro-mar/project-competition/internal/lc3/disasm"
)

const maxFuzzWords = 64

// Any words at all must survive disassembly and reassembly unchanged, which is what lets the
// debugger show memory as source without losing anything.
func FuzzSourceRoundTrip(f *testing.F) {
	f.Add(uint16(0x3000), []byte{0xE2, 0x0B, 0x0F, 0xFF, 0x00, 0x00, 0xC1, 0xC0})
	f.Add(uint16(0xFFFE), []byte{0x0E, 0x01, 0x4F, 0xFF})
	f.Add(uint16(0x0000), []byte{0x80, 0x00, 0xD0, 0x00, 0xF1, 0x25})

	f.Fuzz(func(t *testing.T, origin uint16, data []byte) {
		n := min(len(data)/2, maxFuzzWords, 0x10000-int(origin))
		if n == 0 {
			return
		}

		words := make([]uint32, n)
		for i := range words {
			words[i] = uint32(data[2*i])<<8 | uint32(data[2*i+1])
		}

		src := disasm.Source(uint32(origin), words, nil)

		prog, err := asm.Assemble(src)
		if err != nil {
			t.Fatalf("disassembly does not assemble: %v\n%s", err, src)
		}

		if prog.Origin != uint32(origin) || !reflect.DeepEqual(prog.Words, words) {
			t.Fatalf("reassembled to different words\ngot  %04X\nwant %04X\n%s", prog.Words, words, src)
		}
	})
}
