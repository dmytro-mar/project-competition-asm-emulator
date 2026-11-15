package lc3

import (
	"errors"
	"fmt"

	"github.com/dmytro-mar/project-competition/internal/machine"
)

var ErrInvalidObject = errors.New("invalid object file")

// PC is left alone so that loading never disturbs a running program; the caller decides
// whether the returned origin becomes the start address.
func LoadObject(m *machine.Machine, data []byte) (uint32, error) {
	if len(data) < 2 {
		return 0, fmt.Errorf("%w: missing origin", ErrInvalidObject)
	}

	if len(data)%2 != 0 {
		return 0, fmt.Errorf("%w: odd length %d bytes", ErrInvalidObject, len(data))
	}

	origin := uint32(data[0])<<8 | uint32(data[1])

	words := make([]uint32, len(data)/2-1)
	for i := range words {
		words[i] = uint32(data[2+2*i])<<8 | uint32(data[3+2*i])
	}

	if err := m.Load(origin, words); err != nil {
		return 0, fmt.Errorf("%w: %w", ErrInvalidObject, err)
	}

	return origin, nil
}
