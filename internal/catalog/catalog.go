// Package catalog holds the PC parts a player can buy and maps each one to its effect on the
// emulator. The parts themselves live in catalog.json, so prices and tiers can be tuned without
// touching code.
package catalog

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

type Kind string

const (
	CPU     Kind = "cpu"
	RAM     Kind = "ram"
	Monitor Kind = "monitor"
)

// Kinds lists every kind a working PC needs one part of, in the order a build is shown.
var Kinds = []Kind{CPU, RAM, Monitor}

type Display string

const (
	Text   Display = "text"
	Mono   Display = "mono"
	Colour Display = "colour"
)

// MaxRAMWords is the user memory from x3000 up to video memory at xC000.
const MaxRAMWords = 0xC000 - 0x3000

// The fields after Requires are the part's effect; only the one matching its kind is set.
type Part struct {
	ID       string `json:"id"`
	Kind     Kind   `json:"kind"`
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Requires string `json:"requires,omitempty"`

	// Description is the shop's sales pitch: what the part changes for the player.
	Description string `json:"description"`

	ClockHz uint64  `json:"clockHz,omitempty"`
	Words   int     `json:"words,omitempty"`
	Display Display `json:"display,omitempty"`
}

// Build is what a set of installed parts makes of the emulator.
type Build struct {
	ClockHz  uint64
	RAMWords int
	Display  Display
}

//go:embed catalog.json
var data []byte

var parts = sync.OnceValues(func() ([]Part, error) {
	return Parse(data)
})

func All() ([]Part, error) {
	return parts()
}

// Parse requires every part to have a known kind with its effect set, unique ids, requirements
// that lead back through earlier tiers of the same kind, and exactly one free starter per kind,
// which is what a new player begins with.
func Parse(raw []byte) ([]Part, error) {
	var file struct {
		Parts []Part `json:"parts"`
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}

	byID := make(map[string]Part, len(file.Parts))

	for _, p := range file.Parts {
		if p.ID == "" || p.Name == "" || p.Description == "" {
			return nil, fmt.Errorf("catalog: part %q needs an id, a name and a description", p.ID)
		}

		if _, dup := byID[p.ID]; dup {
			return nil, fmt.Errorf("catalog: part %q is listed twice", p.ID)
		}

		if err := checkEffect(p); err != nil {
			return nil, fmt.Errorf("catalog: part %q: %w", p.ID, err)
		}

		byID[p.ID] = p
	}

	starters := map[Kind]int{}

	for _, p := range file.Parts {
		if p.Requires == "" {
			if p.Price != 0 {
				return nil, fmt.Errorf("catalog: part %q requires nothing, so it must be a free starter", p.ID)
			}

			starters[p.Kind]++

			continue
		}

		if err := checkChain(p, byID); err != nil {
			return nil, fmt.Errorf("catalog: part %q: %w", p.ID, err)
		}
	}

	for _, k := range Kinds {
		if starters[k] != 1 {
			return nil, fmt.Errorf("catalog: %s needs exactly one starter part, found %d", k, starters[k])
		}
	}

	return file.Parts, nil
}

func checkEffect(p Part) error {
	if p.Price < 0 {
		return fmt.Errorf("negative price %d", p.Price)
	}

	set := 0

	for _, isSet := range []bool{p.ClockHz != 0, p.Words != 0, p.Display != ""} {
		if isSet {
			set++
		}
	}

	if set != 1 {
		return errors.New("needs exactly one effect: clockHz, words or display")
	}

	switch p.Kind {
	case CPU:
		if p.ClockHz == 0 {
			return errors.New("a cpu needs clockHz")
		}
	case RAM:
		if p.Words <= 0 || p.Words > MaxRAMWords {
			return fmt.Errorf("ram needs words in 1..%d", MaxRAMWords)
		}
	case Monitor:
		if p.Display != Text && p.Display != Mono && p.Display != Colour {
			return fmt.Errorf("a monitor needs display text, mono or colour, got %q", p.Display)
		}
	default:
		return fmt.Errorf("unknown kind %q", p.Kind)
	}

	return nil
}

// Following the requirements back to a starter also rules out loops.
func checkChain(p Part, byID map[string]Part) error {
	seen := map[string]bool{p.ID: true}

	for cur := p; cur.Requires != ""; {
		next, ok := byID[cur.Requires]
		if !ok {
			return fmt.Errorf("requires unknown part %q", cur.Requires)
		}

		if next.Kind != p.Kind {
			return fmt.Errorf("requires %q, which is a %s, not a %s", next.ID, next.Kind, p.Kind)
		}

		if seen[next.ID] {
			return fmt.Errorf("requirements loop back to %q", next.ID)
		}

		seen[next.ID] = true
		cur = next
	}

	return nil
}

// Assemble needs exactly one part of each kind.
func Assemble(ids []string) (Build, error) {
	all, err := All()
	if err != nil {
		return Build{}, err
	}

	byID := make(map[string]Part, len(all))
	for _, p := range all {
		byID[p.ID] = p
	}

	var b Build

	have := map[Kind]string{}

	for _, id := range ids {
		p, ok := byID[id]
		if !ok {
			return Build{}, fmt.Errorf("unknown part %q", id)
		}

		if other, dup := have[p.Kind]; dup {
			return Build{}, fmt.Errorf("two %s parts: %q and %q", p.Kind, other, id)
		}

		have[p.Kind] = id

		switch p.Kind {
		case CPU:
			b.ClockHz = p.ClockHz
		case RAM:
			b.RAMWords = p.Words
		case Monitor:
			b.Display = p.Display
		}
	}

	for _, k := range Kinds {
		if have[k] == "" {
			return Build{}, fmt.Errorf("no %s installed", k)
		}
	}

	return b, nil
}
