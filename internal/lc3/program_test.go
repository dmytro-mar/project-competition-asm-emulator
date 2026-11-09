package lc3_test

import (
	"testing"

	"github.com/dmytro-mar/project-competition/internal/lc3"
)

const (
	loopAddr  = 0x3003
	endAddr   = 0x3009
	countAddr = 0x300A
	sumAddr   = 0x300B
	arrayAddr = 0x300C
)

func pcRel(at, target int) int { return target - (at + 1) }

func sumArrayProgram() []uint32 {
	return []uint32{
		lea(1, pcRel(0x3000, arrayAddr)),
		ld(2, pcRel(0x3001, countAddr)),
		andImm(0, 0, 0),
		ldr(3, 1, 0),
		addReg(0, 0, 3),
		addImm(1, 1, 1),
		addImm(2, 2, -1),
		br(false, false, true, pcRel(0x3007, loopAddr)),
		st(0, pcRel(0x3008, sumAddr)),
		br(true, true, true, pcRel(endAddr, endAddr)),
		5,
		0,
		3, 7, 0xFFFE, 10, 100,
	}
}

func TestSumArrayProgram(t *testing.T) {
	m := lc3.New()
	if err := m.Load(lc3.ResetPC, sumArrayProgram()); err != nil {
		t.Fatal(err)
	}

	if _, err := m.Run(1000); err != nil {
		t.Fatal(err)
	}

	check(t, m, expect{
		regs:   map[int]uint32{0: 118, 1: arrayAddr + 5, 2: 0},
		mem:    map[uint32]uint32{sumAddr: 118},
		pc:     endAddr,
		status: lc3.FlagZ,
	})
}

func TestSumArrayProgramEncoding(t *testing.T) {
	want := []uint32{0xE20B, 0x2408, 0x5020, 0x6640, 0x1003, 0x1261, 0x14BF, 0x03FB, 0x3002, 0x0FFF}

	for i, w := range want {
		if got := sumArrayProgram()[i]; got != w {
			t.Errorf("word %d: x%04X, want x%04X", i, got, w)
		}
	}
}
