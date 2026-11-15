package asm

import (
	"fmt"
	"sort"
	"strings"
)

type Program struct {
	Origin  uint32
	Words   []uint32
	Symbols map[string]uint32

	// Lines holds the 1-based source line of each word, so a debugger can map the PC back to the source.
	Lines []int
}

// Object returns the program in the .obj format that lc3.LoadObject and lc3as use:
// the origin followed by every word, all big-endian.
func (p Program) Object() []byte {
	data := make([]byte, 0, 2*(len(p.Words)+1))
	data = append(data, byte(p.Origin>>8), byte(p.Origin))

	for _, w := range p.Words {
		data = append(data, byte(w>>8), byte(w))
	}

	return data
}

type Error struct {
	Line    int
	Message string
}

func (e Error) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Message)
}

// Errors holds every problem found, not just the first, so a player can fix them all in one go.
type Errors []Error

func (es Errors) Error() string {
	lines := make([]string, len(es))
	for i, e := range es {
		lines[i] = e.Error()
	}

	return strings.Join(lines, "\n")
}

type statement struct {
	line  int
	label string
	op    string
	args  []token
	addr  uint32
}

type assembler struct {
	statements []statement
	symbols    map[string]uint32
	errs       Errors
}

func Assemble(source string) (Program, error) {
	a := &assembler{symbols: map[string]uint32{}}

	origin, ok := a.firstPass(source)
	if !ok {
		return Program{}, a.errs
	}

	prog := Program{Origin: origin, Symbols: a.symbols}

	for _, st := range a.statements {
		words, err := a.encode(st)
		if err != nil {
			a.fail(st.line, err.Error())
			continue
		}

		for _, w := range words {
			prog.Words = append(prog.Words, w)
			prog.Lines = append(prog.Lines, st.line)
		}
	}

	if len(a.errs) > 0 {
		sort.SliceStable(a.errs, func(i, j int) bool { return a.errs[i].Line < a.errs[j].Line })
		return Program{}, a.errs
	}

	return prog, nil
}

func (a *assembler) fail(line int, format string, args ...any) {
	a.errs = append(a.errs, Error{Line: line, Message: fmt.Sprintf(format, args...)})
}

// firstPass parses every line, assigns addresses and collects labels, so that the second pass
// can resolve labels that are used before they are defined.
func (a *assembler) firstPass(source string) (uint32, bool) {
	var origin, addr uint32

	started := false

	for i, text := range strings.Split(source, "\n") {
		line := i + 1

		st, ok := a.parseLine(line, text)
		if !ok || (st.label == "" && st.op == "") {
			continue
		}

		if !started {
			if st.op != ".ORIG" {
				a.fail(line, "expected .ORIG before the first instruction")
				return 0, false
			}

			if st.label != "" {
				a.fail(line, "a label cannot be placed on .ORIG")
			}

			n, err := number(st, 0, 0, 0xFFFF)
			if err != nil {
				a.fail(line, ".ORIG: %v", err)
				return 0, false
			}

			origin, addr, started = uint32(n), uint32(n), true

			continue
		}

		if st.label != "" {
			a.define(line, st.label, addr)
		}

		if st.op == ".END" {
			break
		}

		if st.op == "" {
			continue
		}

		if st.op == ".ORIG" {
			a.fail(line, "only one .ORIG is allowed")
			continue
		}

		size, err := sizeOf(st)
		if err != nil {
			a.fail(line, "%s: %v", st.op, err)
			continue
		}

		if uint64(addr)+uint64(size) > 0x10000 {
			a.fail(line, "program does not fit below xFFFF")
			return origin, false
		}

		st.addr = addr
		a.statements = append(a.statements, st)
		addr += size
	}

	if !started && len(a.errs) == 0 {
		a.fail(1, "program is empty: expected .ORIG")
	}

	return origin, started
}

func (a *assembler) parseLine(line int, text string) (statement, bool) {
	st := statement{line: line}

	tokens, err := lex(text)
	if err != nil {
		a.fail(line, "%v", err)
		return st, false
	}

	if len(tokens) == 0 {
		return st, true
	}

	first := tokens[0]
	if first.kind != tokName {
		a.fail(line, "expected a label or instruction, got %s", first)
		return st, false
	}

	if !isOperation(first.text) {
		if err := checkLabel(first.text); err != nil {
			a.fail(line, "%v", err)
			return st, false
		}

		st.label = first.text
		tokens = tokens[1:]

		if len(tokens) == 0 {
			return st, true
		}

		// A misspelled instruction would otherwise be read as a label, and the error would
		// blame its first operand instead.
		if tokens[0].kind != tokName || !isOperation(tokens[0].text) {
			a.fail(line, "unknown instruction %s", first)
			return st, false
		}
	}

	st.op = strings.ToUpper(tokens[0].text)

	st.args, err = operands(tokens[1:])
	if err != nil {
		a.fail(line, "%s: %v", st.op, err)
		return st, false
	}

	return st, true
}

// operands drops the separating commas; they are optional, but two in a row or a trailing one is a mistake.
func operands(tokens []token) ([]token, error) {
	var args []token

	expectValue := true

	for _, t := range tokens {
		if t.kind == tokComma {
			if expectValue {
				return nil, fmt.Errorf("unexpected comma")
			}

			expectValue = true

			continue
		}

		args = append(args, t)
		expectValue = false
	}

	if expectValue && len(args) > 0 {
		return nil, fmt.Errorf("unexpected comma at end of line")
	}

	return args, nil
}

func (a *assembler) define(line int, label string, addr uint32) {
	key := strings.ToUpper(label)
	if _, dup := a.symbols[key]; dup {
		a.fail(line, "label %s is already defined", label)
		return
	}

	a.symbols[key] = addr
}

func checkLabel(name string) error {
	if strings.HasPrefix(name, ".") {
		return fmt.Errorf("unknown directive %s", name)
	}

	if _, ok := register(name); ok {
		return fmt.Errorf("%s is a register and cannot be a label", name)
	}

	return nil
}

func sizeOf(st statement) (uint32, error) {
	switch st.op {
	case ".BLKW":
		n, err := number(st, 0, 1, 0x10000)
		return uint32(n), err

	case ".STRINGZ":
		if len(st.args) != 1 || st.args[0].kind != tokString {
			return 0, fmt.Errorf("expected one string")
		}

		return uint32(len(st.args[0].str)) + 1, nil

	default:
		return 1, nil
	}
}

func number(st statement, index, lo, hi int) (int, error) {
	if len(st.args) != index+1 {
		return 0, fmt.Errorf("expected %d operand(s), got %d", index+1, len(st.args))
	}

	t := st.args[index]
	if t.kind != tokNumber {
		return 0, fmt.Errorf("expected a number, got %s", t)
	}

	if t.num < lo || t.num > hi {
		return 0, fmt.Errorf("%s is outside %d..%d", t.text, lo, hi)
	}

	return t.num, nil
}
