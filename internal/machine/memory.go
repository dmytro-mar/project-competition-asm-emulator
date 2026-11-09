package machine

type Memory interface {
	Size() int
	Read(addr uint32) uint32
	Write(addr, value uint32)
}

type Memory16 struct {
	words []uint16
}

func NewMemory16(size int) *Memory16 {
	return &Memory16{words: make([]uint16, size)}
}

func (m *Memory16) Size() int {
	return len(m.words)
}

// Addresses past the installed RAM behave like an unpopulated bus instead of failing,
// because smaller RAM upgrades still expose the full address space to programs.
func (m *Memory16) Read(addr uint32) uint32 {
	if int(addr) >= len(m.words) {
		return 0
	}

	return uint32(m.words[addr])
}

func (m *Memory16) Write(addr, value uint32) {
	if int(addr) >= len(m.words) {
		return
	}

	m.words[addr] = uint16(value)
}
