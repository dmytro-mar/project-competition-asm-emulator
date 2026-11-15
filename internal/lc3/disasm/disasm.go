// Package disasm turns LC-3 machine code back into assembly.
package disasm

import (
	"fmt"
	"sort"
	"strings"

	"github.com/dmytro-mar/project-competition/internal/lc3"
)

const minLabelWidth = 8

var trapAliases = map[uint32]string{
	lc3.TrapGETC:      "GETC",
	lc3.TrapOUT:       "OUT",
	lc3.TrapPUTS:      "PUTS",
	lc3.TrapIN:        "IN",
	lc3.TrapPUTSP:     "PUTSP",
	lc3.TrapHALT:      "HALT",
	lc3.TrapDrawPixel: "DRAW_PIXEL",
}

// operandFunc formats the operand of a PC-relative instruction, given the address it reaches
// and the encoded offset, so the debugger and the source writer can show it differently.
type operandFunc func(target uint32, offset int) string

// Instruction disassembles one word for the debugger; PC-relative operands show the address
// they reach, since a raw offset means little when reading memory.
func Instruction(addr, word uint32) string {
	return format(addr, word, func(target uint32, _ int) string { return hex(target) })
}

// Source writes assembly that assembles back to exactly these words. Words cannot be told
// apart as code or data, so each one is written as the instruction it encodes, or as .FILL
// when no instruction encodes to it. Targets inside the program get a label: its symbol
// name when known, otherwise one made from the address.
func Source(origin uint32, words []uint32, symbols map[string]uint32) string {
	end := origin + uint32(len(words))
	labels := labelNames(origin, end, symbols)

	used := make(map[string]bool, len(labels))
	for _, name := range labels {
		used[name] = true
	}

	operand := func(target uint32, offset int) string {
		if target < origin || target >= end {
			return fmt.Sprintf("#%d", offset)
		}

		if name, ok := labels[target]; ok {
			return name
		}

		name := fmt.Sprintf("L%04X", target)
		for used[name] {
			name += "_"
		}

		labels[target] = name
		used[name] = true

		return name
	}

	lines := make([]string, len(words))
	for i, w := range words {
		lines[i] = format(origin+uint32(i), w, operand)
	}

	width := minLabelWidth
	for _, name := range labels {
		width = max(width, len(name)+1)
	}

	var b strings.Builder

	pad := strings.Repeat(" ", width)
	fmt.Fprintf(&b, "%s.ORIG %s\n", pad, hex(origin))

	for i, line := range lines {
		fmt.Fprintf(&b, "%-*s%s\n", width, labels[origin+uint32(i)], line)
	}

	fmt.Fprintf(&b, "%s.END\n", pad)

	return b.String()
}

// When several symbols share an address only one can label the line; the alphabetically
// first is chosen so the output does not depend on map order.
func labelNames(origin, end uint32, symbols map[string]uint32) map[uint32]string {
	names := make([]string, 0, len(symbols))
	for name := range symbols {
		names = append(names, name)
	}

	sort.Strings(names)

	labels := make(map[uint32]string)

	for _, name := range names {
		addr := symbols[name]
		if _, taken := labels[addr]; !taken && addr >= origin && addr < end {
			labels[addr] = name
		}
	}

	return labels
}

func format(addr, word uint32, operand operandFunc) string {
	dr := field(word, 11, 9)
	sr1 := field(word, 8, 6)
	pcRelative := func(width uint) string {
		off := signed(field(word, width-1, 0), width)
		return operand((addr+1+uint32(off))&0xFFFF, off)
	}

	switch op := word >> 12; op {
	case lc3.OpADD, lc3.OpAND:
		name := map[uint32]string{lc3.OpADD: "ADD", lc3.OpAND: "AND"}[op]

		if field(word, 5, 5) == 1 {
			return fmt.Sprintf("%s R%d, R%d, #%d", name, dr, sr1, signed(field(word, 4, 0), 5))
		}

		if field(word, 4, 3) == 0 {
			return fmt.Sprintf("%s R%d, R%d, R%d", name, dr, sr1, field(word, 2, 0))
		}

	case lc3.OpNOT:
		if field(word, 5, 0) == 0x3F {
			return fmt.Sprintf("NOT R%d, R%d", dr, sr1)
		}

	case lc3.OpBR:
		// With no condition flags the branch is never taken, and the assembler has no
		// spelling for it: a plain BR always branches.
		if dr != 0 {
			return "BR" + conditions(dr) + " " + pcRelative(9)
		}

	case lc3.OpJMP:
		if dr == 0 && field(word, 5, 0) == 0 {
			if sr1 == lc3.R7 {
				return "RET"
			}

			return fmt.Sprintf("JMP R%d", sr1)
		}

	case lc3.OpJSR:
		if field(word, 11, 11) == 1 {
			return "JSR " + pcRelative(11)
		}

		if field(word, 10, 9) == 0 && field(word, 5, 0) == 0 {
			return fmt.Sprintf("JSRR R%d", sr1)
		}

	case lc3.OpLD, lc3.OpLDI, lc3.OpLEA, lc3.OpST, lc3.OpSTI:
		name := map[uint32]string{lc3.OpLD: "LD", lc3.OpLDI: "LDI", lc3.OpLEA: "LEA", lc3.OpST: "ST", lc3.OpSTI: "STI"}[op]
		return fmt.Sprintf("%s R%d, %s", name, dr, pcRelative(9))

	case lc3.OpLDR, lc3.OpSTR:
		name := map[uint32]string{lc3.OpLDR: "LDR", lc3.OpSTR: "STR"}[op]
		return fmt.Sprintf("%s R%d, R%d, #%d", name, dr, sr1, signed(field(word, 5, 0), 6))

	case lc3.OpTRAP:
		if field(word, 11, 8) == 0 {
			vector := field(word, 7, 0)
			if alias, ok := trapAliases[vector]; ok {
				return alias
			}

			return fmt.Sprintf("TRAP x%02X", vector)
		}
	}

	return ".FILL " + hex(word)
}

func conditions(nzp uint32) string {
	var s string

	for i, flag := range "nzp" {
		if nzp&(4>>i) != 0 {
			s += string(flag)
		}
	}

	return s
}

func field(word uint32, hi, lo uint) uint32 {
	return word >> lo & (1<<(hi-lo+1) - 1)
}

func signed(v uint32, width uint) int {
	if v&(1<<(width-1)) != 0 {
		return int(v) - 1<<width
	}

	return int(v)
}

func hex(v uint32) string {
	return fmt.Sprintf("x%04X", v)
}
