package lc3_test

import (
	"errors"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3"
)

func TestLoadObject(t *testing.T) {
	m := lc3.New()

	origin, err := lc3.LoadObject(m, []byte{0x30, 0x00, 0xE2, 0x0B, 0x12, 0x34})
	if err != nil {
		t.Fatal(err)
	}

	if origin != 0x3000 {
		t.Fatalf("origin = x%04X, want x3000", origin)
	}

	check(t, m, expect{
		mem:    map[uint32]uint32{0x3000: 0xE20B, 0x3001: 0x1234},
		pc:     lc3.ResetPC,
		status: lc3.FlagZ,
	})
}

func TestLoadObjectRunsSumArrayProgram(t *testing.T) {
	data := []byte{0x30, 0x00}
	for _, w := range sumArrayProgram() {
		data = append(data, byte(w>>8), byte(w))
	}

	m := lc3.New()

	if _, err := lc3.LoadObject(m, data); err != nil {
		t.Fatal(err)
	}

	if _, err := m.Run(1000); err != nil {
		t.Fatal(err)
	}

	if got := m.Memory.Read(sumAddr); got != 118 {
		t.Fatalf("sum = %d, want 118", got)
	}
}

func TestLoadObjectRejectsInvalidFiles(t *testing.T) {
	tests := map[string][]byte{
		"empty":           {},
		"half origin":     {0x30},
		"odd length":      {0x30, 0x00, 0x12},
		"past end of RAM": {0xFF, 0xFF, 0x00, 0x01, 0x00, 0x02},
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := lc3.LoadObject(lc3.New(), data); !errors.Is(err, lc3.ErrInvalidObject) {
				t.Fatalf("got %v, want ErrInvalidObject", err)
			}
		})
	}
}
