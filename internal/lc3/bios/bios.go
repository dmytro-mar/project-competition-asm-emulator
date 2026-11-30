// Package bios is the in-game LC-3 operating system: trap routines written in LC-3 assembly
// that user programs call with TRAP.
package bios

import (
	_ "embed"
	"fmt"
	"sync"

	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
	"github.com/dmytro-mar/project-competition/internal/machine"
)

const vectorCount = 0x100

//go:embed os.asm
var source string

// The OS is assembled from source at startup rather than shipped as an .obj, so the
// assembly in os.asm is the only copy and cannot drift from what runs.
var image = sync.OnceValues(func() (asm.Program, error) {
	prog, err := asm.Assemble(source)
	if err != nil {
		return asm.Program{}, fmt.Errorf("assemble os: %w", err)
	}

	// The assembler has no way to repeat a value, so the table leaves unused vectors empty
	// in os.asm and they are pointed at BAD_TRAP here instead of 249 identical .FILL lines.
	bad := prog.Symbols["BAD_TRAP"]
	for v := range vectorCount {
		if prog.Words[v] == 0 {
			prog.Words[v] = bad
		}
	}

	return prog, nil
})

// Image returns the assembled OS; its symbols name each routine's address.
func Image() (asm.Program, error) {
	return image()
}

// Install loads the OS into memory without changing where user programs start.
func Install(m *machine.Machine) error {
	prog, err := image()
	if err != nil {
		return err
	}

	return lc3.LoadSystem(m, prog.Origin, prog.Words)
}
