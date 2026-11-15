package asm

import (
	"fmt"
	"strings"

	"github.com/dmytro-mar/project-competition/internal/lc3"
)

var trapAliases = map[string]uint32{
	"GETC":  lc3.TrapGETC,
	"OUT":   lc3.TrapOUT,
	"PUTS":  lc3.TrapPUTS,
	"IN":    lc3.TrapIN,
	"PUTSP": lc3.TrapPUTSP,
	"HALT":  lc3.TrapHALT,

	"DRAW_PIXEL": lc3.TrapDrawPixel,
}

var operations = map[string]bool{
	"ADD": true, "AND": true, "NOT": true, "JMP": true, "RET": true, "JSR": true, "JSRR": true,
	"LD": true, "LDI": true, "LDR": true, "LEA": true, "ST": true, "STI": true, "STR": true,
	"TRAP": true, "RTI": true,
	".ORIG": true, ".FILL": true, ".BLKW": true, ".STRINGZ": true, ".END": true,
}

func isOperation(name string) bool {
	upper := strings.ToUpper(name)
	_, alias := trapAliases[upper]
	_, branch := branchFlags(upper)

	return operations[upper] || alias || branch
}

// branchFlags accepts the condition letters in any order but each at most once; a bare BR
// branches always, as in lc3as.
func branchFlags(op string) (uint32, bool) {
	if !strings.HasPrefix(op, "BR") {
		return 0, false
	}

	conds := op[2:]
	if conds == "" {
		return lc3.FlagN | lc3.FlagZ | lc3.FlagP, true
	}

	var flags uint32

	for _, c := range conds {
		var f uint32

		switch c {
		case 'N':
			f = lc3.FlagN
		case 'Z':
			f = lc3.FlagZ
		case 'P':
			f = lc3.FlagP
		default:
			return 0, false
		}

		if flags&f != 0 {
			return 0, false
		}

		flags |= f
	}

	return flags, true
}

func register(name string) (uint32, bool) {
	if len(name) != 2 || (name[0] != 'R' && name[0] != 'r') || name[1] < '0' || name[1] > '7' {
		return 0, false
	}

	return uint32(name[1] - '0'), true
}

func (a *assembler) encode(st statement) ([]uint32, error) {
	if vec, ok := trapAliases[st.op]; ok {
		if err := arity(st, 0); err != nil {
			return nil, err
		}

		return word(lc3.OpTRAP<<12 | vec), nil
	}

	if flags, ok := branchFlags(st.op); ok {
		if err := arity(st, 1); err != nil {
			return nil, err
		}

		off, err := a.offset(st, 0, 9)

		return word(lc3.OpBR<<12 | flags<<9 | off), err
	}

	switch st.op {
	case "ADD", "AND":
		return a.encodeALU(st)
	case "NOT":
		return a.encodeRegs(st, lc3.OpNOT<<12|0x3F, 9, 6)
	case "JMP":
		return a.encodeRegs(st, lc3.OpJMP<<12, 6)
	case "RET":
		return a.encodeRegs(st, lc3.OpJMP<<12|lc3.R7<<6)
	case "JSRR":
		return a.encodeRegs(st, lc3.OpJSR<<12, 6)
	case "JSR":
		return a.encodeJSR(st)
	case "LD", "LDI", "LEA", "ST", "STI":
		return a.encodePCRelative(st)
	case "LDR", "STR":
		return a.encodeBaseOffset(st)
	case "TRAP":
		return a.encodeTrap(st)
	case "RTI":
		return nil, fmt.Errorf("RTI is not supported: this LC-3 has no privilege levels")
	case ".FILL":
		return a.encodeFill(st)
	case ".BLKW":
		n, err := number(st, 0, 1, 0x10000)
		return make([]uint32, n), err
	case ".STRINGZ":
		return encodeString(st.args[0].str), nil
	}

	return nil, fmt.Errorf("unknown instruction %s", st.op)
}

func word(w uint32) []uint32 {
	return []uint32{w}
}

func arity(st statement, n int) error {
	if len(st.args) != n {
		return fmt.Errorf("%s expects %d operand(s), got %d", st.op, n, len(st.args))
	}

	return nil
}

var aluOpcodes = map[string]uint32{"ADD": lc3.OpADD, "AND": lc3.OpAND}

func (a *assembler) encodeALU(st statement) ([]uint32, error) {
	if err := arity(st, 3); err != nil {
		return nil, err
	}

	dr, err1 := reg(st, 0)
	sr1, err2 := reg(st, 1)

	if err := firstError(err1, err2); err != nil {
		return nil, err
	}

	w := aluOpcodes[st.op]<<12 | dr<<9 | sr1<<6

	if st.args[2].kind == tokNumber {
		imm, err := signed(st.args[2], 5)
		return word(w | 1<<5 | imm), err
	}

	sr2, err := reg(st, 2)

	return word(w | sr2), err
}

// encodeRegs handles the instructions whose operands are only registers, each placed at the given bit.
func (a *assembler) encodeRegs(st statement, base uint32, shifts ...uint) ([]uint32, error) {
	if err := arity(st, len(shifts)); err != nil {
		return nil, err
	}

	w := base

	for i, shift := range shifts {
		r, err := reg(st, i)
		if err != nil {
			return nil, err
		}

		w |= r << shift
	}

	return word(w), nil
}

func (a *assembler) encodeJSR(st statement) ([]uint32, error) {
	if err := arity(st, 1); err != nil {
		return nil, err
	}

	off, err := a.offset(st, 0, 11)

	return word(lc3.OpJSR<<12 | 1<<11 | off), err
}

var pcRelativeOpcodes = map[string]uint32{
	"LD": lc3.OpLD, "LDI": lc3.OpLDI, "LEA": lc3.OpLEA, "ST": lc3.OpST, "STI": lc3.OpSTI,
}

func (a *assembler) encodePCRelative(st statement) ([]uint32, error) {
	if err := arity(st, 2); err != nil {
		return nil, err
	}

	r, err := reg(st, 0)
	if err != nil {
		return nil, err
	}

	off, err := a.offset(st, 1, 9)

	return word(pcRelativeOpcodes[st.op]<<12 | r<<9 | off), err
}

func (a *assembler) encodeBaseOffset(st statement) ([]uint32, error) {
	if err := arity(st, 3); err != nil {
		return nil, err
	}

	r, err1 := reg(st, 0)
	base, err2 := reg(st, 1)

	if err := firstError(err1, err2); err != nil {
		return nil, err
	}

	if st.args[2].kind != tokNumber {
		return nil, fmt.Errorf("%s expects a number as offset, got %s", st.op, st.args[2])
	}

	off, err := signed(st.args[2], 6)

	op := uint32(lc3.OpLDR)
	if st.op == "STR" {
		op = lc3.OpSTR
	}

	return word(op<<12 | r<<9 | base<<6 | off), err
}

func (a *assembler) encodeTrap(st statement) ([]uint32, error) {
	if err := arity(st, 1); err != nil {
		return nil, err
	}

	t := st.args[0]
	if t.kind != tokNumber || t.num < 0 || t.num > 0xFF {
		return nil, fmt.Errorf("TRAP expects a vector in x00..xFF, got %s", t)
	}

	return word(lc3.OpTRAP<<12 | uint32(t.num)), nil
}

func (a *assembler) encodeFill(st statement) ([]uint32, error) {
	if err := arity(st, 1); err != nil {
		return nil, err
	}

	t := st.args[0]

	switch t.kind {
	case tokName:
		addr, err := a.lookup(t)
		return word(addr), err

	case tokNumber:
		if t.num < -0x8000 || t.num > 0xFFFF {
			return nil, fmt.Errorf("%s does not fit in 16 bits", t.text)
		}

		return word(uint32(t.num) & 0xFFFF), nil

	default:
		return nil, fmt.Errorf(".FILL expects a number or label, got %s", t)
	}
}

func encodeString(s string) []uint32 {
	words := make([]uint32, 0, len(s)+1)
	for i := 0; i < len(s); i++ {
		words = append(words, uint32(s[i]))
	}

	return append(words, 0)
}

func reg(st statement, index int) (uint32, error) {
	t := st.args[index]
	if t.kind == tokName {
		if r, ok := register(t.text); ok {
			return r, nil
		}
	}

	return 0, fmt.Errorf("%s expects a register (R0-R7) as operand %d, got %s", st.op, index+1, t)
}

func signed(t token, width uint) (uint32, error) {
	lo, hi := -(1 << (width - 1)), 1<<(width-1)-1
	if t.num < lo || t.num > hi {
		return 0, fmt.Errorf("%s does not fit in %d bits (%d..%d)", t.text, width, lo, hi)
	}

	return uint32(t.num) & (1<<width - 1), nil
}

// offset accepts a label, which is turned into a distance from the next instruction, or a
// number, which is used as the distance itself.
func (a *assembler) offset(st statement, index int, width uint) (uint32, error) {
	t := st.args[index]

	switch t.kind {
	case tokNumber:
		return signed(t, width)

	case tokName:
		target, err := a.lookup(t)
		if err != nil {
			return 0, err
		}

		dist := int(target) - int(st.addr+1)
		lo, hi := -(1 << (width - 1)), 1<<(width-1)-1

		if dist < lo || dist > hi {
			return 0, fmt.Errorf("label %s is %d words away, but %s reaches only %d..%d", t.text, dist, st.op, lo, hi)
		}

		return uint32(dist) & (1<<width - 1), nil

	default:
		return 0, fmt.Errorf("%s expects a label or number, got %s", st.op, t)
	}
}

func (a *assembler) lookup(t token) (uint32, error) {
	if _, ok := register(t.text); ok {
		return 0, fmt.Errorf("expected a label, got register %s", t.text)
	}

	addr, ok := a.symbols[strings.ToUpper(t.text)]
	if !ok {
		return 0, fmt.Errorf("undefined label %s", t.text)
	}

	return addr, nil
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}

	return nil
}
