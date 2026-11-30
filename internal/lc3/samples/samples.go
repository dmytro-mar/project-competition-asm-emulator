// Package samples holds the example LC-3 programs shown in the game, which double as tests
// of the assembler, the disassembler and the OS.
package samples

import (
	"embed"
	"fmt"
)

type Sample struct {
	Name   string `json:"name"`
	Title  string `json:"title"`
	Source string `json:"source"`
}

//go:embed *.asm
var files embed.FS

// The list is ordered from simplest to most involved, the order players see them in.
var catalog = []struct{ name, title string }{
	{"hello", "Hello world"},
	{"echo", "Echo keys"},
	{"countdown", "Countdown loop"},
	{"sum", "Array sum"},
	{"factorial", "Factorial with subroutines"},
	{"drawing", "Drawing pixels"},
	{"paint", "Keyboard paint"},
	{"bounce", "Bouncing ball"},
}

func All() ([]Sample, error) {
	list := make([]Sample, len(catalog))

	for i, c := range catalog {
		source, err := files.ReadFile(c.name + ".asm")
		if err != nil {
			return nil, fmt.Errorf("sample %s: %w", c.name, err)
		}

		list[i] = Sample{Name: c.name, Title: c.title, Source: string(source)}
	}

	return list, nil
}
