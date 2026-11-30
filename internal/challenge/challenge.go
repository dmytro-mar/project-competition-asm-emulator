// Package challenge holds the coding tasks a player is paid for and checks solutions against
// their test cases. The tasks live in challenges.json and their starter code in starters/, so
// they can be tuned without touching code.
package challenge

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
)

type Challenge struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Task   string `json:"task"`
	Reward int    `json:"reward"`

	// NeedsPixels fails every case on a text terminal, which has no picture to draw on.
	NeedsPixels bool `json:"needsPixels,omitempty"`

	Cases   []Case `json:"cases"`
	Starter string `json:"-"`
}

// A case types Input on the keyboard, runs the program to HALT and then checks what is set:
// the printed Output, or a Square on the screen.
type Case struct {
	Input  string  `json:"input,omitempty"`
	Output *string `json:"output,omitempty"`
	Square *Square `json:"square,omitempty"`
}

// Square is a filled square of one colour on an otherwise black screen.
type Square struct {
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Size   int    `json:"size"`
	Colour uint32 `json:"colour"`
}

//go:embed challenges.json
var data []byte

//go:embed starters/*.asm
var starters embed.FS

var challenges = sync.OnceValues(func() ([]Challenge, error) {
	return Parse(data, func(id string) ([]byte, error) {
		return starters.ReadFile("starters/" + id + ".asm")
	})
})

func All() ([]Challenge, error) {
	return challenges()
}

func Find(id string) (Challenge, error) {
	all, err := All()
	if err != nil {
		return Challenge{}, err
	}

	for _, c := range all {
		if c.ID == id {
			return c, nil
		}
	}

	return Challenge{}, fmt.Errorf("no challenge %q", id)
}

// Parse requires unique ids, a positive reward, at least one well-formed case, and starter code
// that assembles, so a player's first Check fails on their task rather than on ours.
func Parse(raw []byte, starter func(id string) ([]byte, error)) ([]Challenge, error) {
	var file struct {
		Challenges []Challenge `json:"challenges"`
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("challenges: %w", err)
	}

	seen := map[string]bool{}

	for i := range file.Challenges {
		c := &file.Challenges[i]

		if seen[c.ID] {
			return nil, fmt.Errorf("challenges: %q is listed twice", c.ID)
		}

		seen[c.ID] = true

		if err := check(c); err != nil {
			return nil, fmt.Errorf("challenges: %q: %w", c.ID, err)
		}

		source, err := starter(c.ID)
		if err != nil {
			return nil, fmt.Errorf("challenges: %q has no starter: %w", c.ID, err)
		}

		if _, err := asm.Assemble(string(source)); err != nil {
			return nil, fmt.Errorf("challenges: %q starter: %w", c.ID, err)
		}

		c.Starter = string(source)
	}

	return file.Challenges, nil
}

func check(c *Challenge) error {
	if c.ID == "" || c.Title == "" || c.Task == "" {
		return errors.New("needs an id, a title and a task")
	}

	if c.Reward <= 0 {
		return fmt.Errorf("reward %d must be above 0", c.Reward)
	}

	if len(c.Cases) == 0 {
		return errors.New("needs at least one case")
	}

	for i, tc := range c.Cases {
		if (tc.Output == nil) == (tc.Square == nil) {
			return fmt.Errorf("case %d must check either the output or a square", i+1)
		}

		if s := tc.Square; s != nil && (s.Size <= 0 || s.X < 0 || s.Y < 0 || s.X+s.Size > lc3.ScreenWidth || s.Y+s.Size > lc3.ScreenHeight) {
			return fmt.Errorf("case %d: the square is off the screen", i+1)
		}
	}

	return nil
}
