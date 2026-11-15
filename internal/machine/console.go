package machine

import "fmt"

const (
	// MaxInput bounds keys typed ahead of a program that never reads them.
	MaxInput = 4096

	// MaxOutput keeps only the newest output when a program prints faster than it is published,
	// so an endless print loop at unlimited speed cannot exhaust memory.
	MaxOutput = 1 << 16
)

// Console is the character I/O shared by every ISA; each ISA maps it to its own device registers.
type Console struct {
	input  []byte
	output []byte
}

func (c *Console) Type(text string) error {
	if len(c.input)+len(text) > MaxInput {
		return fmt.Errorf("%d keys already waiting, %d more would exceed the %d key limit", len(c.input), len(text), MaxInput)
	}

	c.input = append(c.input, text...)

	return nil
}

func (c *Console) KeyReady() bool {
	return len(c.input) > 0
}

// ReadKey returns 0 when no key is waiting, like reading an empty keyboard data register.
func (c *Console) ReadKey() byte {
	if len(c.input) == 0 {
		return 0
	}

	key := c.input[0]
	c.input = c.input[1:]

	return key
}

func (c *Console) Print(ch byte) {
	if len(c.output) >= MaxOutput {
		c.output = append(c.output[:0], c.output[len(c.output)-MaxOutput/2:]...)
	}

	c.output = append(c.output, ch)
}

func (c *Console) TakeOutput() string {
	out := string(c.output)
	c.output = c.output[:0]

	return out
}

func (c *Console) Reset() {
	c.input = nil
	c.output = nil
}
