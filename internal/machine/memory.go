package machine

type Memory interface {
	Size() int
	Read(addr uint32) uint32
	Write(addr, value uint32)
}

// RAMWriter is implemented by memories that put devices in front of RAM. Loading a program
// uses it so that words landing on a device address are stored instead of printing or halting.
type RAMWriter interface {
	WriteRAM(addr, value uint32)
}

// LoadChecker is implemented by memories that are not fully populated, so loading a program into
// a missing part fails up front.
type LoadChecker interface {
	CheckLoad(origin uint32, count int) error
}

// Peeker is implemented by memories whose device registers react to being read, such as a
// keyboard register that hands over its key. Peek returns what a read would without that
// reaction, so looking at memory from outside the program never changes what the program sees.
type Peeker interface {
	Peek(addr uint32) uint32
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
