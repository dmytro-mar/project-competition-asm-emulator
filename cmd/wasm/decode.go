//go:build js && wasm

package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"syscall/js"
	"unicode"

	"github.com/dmytro-mar/project-competition/internal/catalog"
	"github.com/dmytro-mar/project-competition/internal/challenge"
	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
	"github.com/dmytro-mar/project-competition/internal/lc3/samples"
	"github.com/dmytro-mar/project-competition/internal/machine"
	"github.com/dmytro-mar/project-competition/internal/runner"
)

const (
	maxWord = 0xFFFF

	// Far beyond any program that fits in 64K words, but stops a runaway paste from stalling the worker.
	maxSource = 1 << 20
)

var errUnknownType = errors.New("unknown message type")

// decode also returns what the reply should carry on success. A message that only asks for
// data returns no command and is answered right away, without waiting for the runner.
func decode(msg js.Value) (runner.Command, map[string]any, error) {
	kind, err := stringField(msg, "type")
	if err != nil {
		return nil, nil, err
	}

	var (
		cmd    runner.Command
		result map[string]any
	)

	switch kind {
	case "loadAsm":
		cmd, result, err = decodeAssembly(msg)
	case "samples":
		result, err = sampleList()
	case "catalog":
		result, err = partList()
	case "install":
		cmd, result, err = decodeInstall(msg)
	case "challenges":
		result, err = challengeList()
	case "check":
		result, err = decodeCheck(msg)
	default:
		cmd, err = decodeCommand(kind, msg)
	}

	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", kind, err)
	}

	return cmd, result, nil
}

func decodeCommand(kind string, msg js.Value) (runner.Command, error) {
	switch kind {
	case "load":
		return decodeLoad(msg)
	case "loadObj":
		return decodeLoadObject(msg)
	case "start":
		return runner.Start{}, nil
	case "pause":
		return runner.Pause{}, nil
	case "step":
		return runner.Step{}, nil
	case "reset":
		return runner.Reset{}, nil
	case "run":
		steps, err := integer(msg.Get("steps"), "steps", 0, math.MaxInt32)
		return runner.Run{Steps: steps}, err
	case "setClock":
		hz, err := integer(msg.Get("hz"), "hz", 0, runner.MaxClockHz)
		return runner.SetClock{Hz: uint64(hz)}, err
	case "watch":
		return decodeWatch(msg)
	case "input":
		return decodeInput(msg)
	case "setBreakpoints":
		addresses, err := wordArray(msg.Get("addresses"), "addresses")
		return runner.SetBreakpoints{Addresses: addresses}, err
	default:
		return nil, errUnknownType
	}
}

func decodeLoad(msg js.Value) (runner.Command, error) {
	origin, err := integer(msg.Get("origin"), "origin", 0, maxWord)
	if err != nil {
		return nil, err
	}

	words, err := wordArray(msg.Get("words"), "words")
	if err != nil {
		return nil, err
	}

	return runner.Load{Origin: uint32(origin), Words: words}, nil
}

func decodeAssembly(msg js.Value) (runner.Command, map[string]any, error) {
	source, err := stringField(msg, "source")
	if err != nil {
		return nil, nil, err
	}

	if len(source) > maxSource {
		return nil, nil, fmt.Errorf("source: %d bytes is above the %d byte limit", len(source), maxSource)
	}

	prog, err := asm.Assemble(source)
	if err != nil {
		return nil, nil, err
	}

	symbols := make(map[string]any, len(prog.Symbols))
	for name, addr := range prog.Symbols {
		symbols[name] = addr
	}

	// Lines lets the editor map addresses to source lines, for breakpoints and the current instruction.
	lines := make([]any, len(prog.Lines))
	for i, line := range prog.Lines {
		lines[i] = line
	}

	result := map[string]any{"origin": prog.Origin, "length": len(prog.Words), "symbols": symbols, "lines": lines}

	return runner.Load{Origin: prog.Origin, Words: prog.Words}, result, nil
}

func sampleList() (map[string]any, error) {
	all, err := samples.All()
	if err != nil {
		return nil, err
	}

	list := make([]any, len(all))
	for i, s := range all {
		list[i] = map[string]any{"name": s.Name, "title": s.Title, "source": s.Source}
	}

	return map[string]any{"samples": list}, nil
}

func partList() (map[string]any, error) {
	parts, err := catalog.All()
	if err != nil {
		return nil, err
	}

	list := make([]any, len(parts))

	for i, p := range parts {
		part := map[string]any{"id": p.ID, "kind": string(p.Kind), "name": p.Name, "price": p.Price, "requires": p.Requires, "description": p.Description}

		switch p.Kind {
		case catalog.CPU:
			part["clockHz"] = p.ClockHz
		case catalog.RAM:
			part["words"] = p.Words
		case catalog.Monitor:
			part["display"] = string(p.Display)
		}

		list[i] = part
	}

	return map[string]any{"parts": list}, nil
}

func challengeList() (map[string]any, error) {
	all, err := challenge.All()
	if err != nil {
		return nil, err
	}

	list := make([]any, len(all))
	for i, c := range all {
		list[i] = map[string]any{"id": c.ID, "title": c.Title, "task": c.Task, "reward": c.Reward, "starter": c.Starter}
	}

	return map[string]any{"challenges": list}, nil
}

// Checking runs here rather than in the runner: it uses machines of its own, so the program on the
// Computer screen keeps running, and it is over before the next message is read.
func decodeCheck(msg js.Value) (map[string]any, error) {
	id, err := stringField(msg, "challenge")
	if err != nil {
		return nil, err
	}

	source, err := stringField(msg, "source")
	if err != nil {
		return nil, err
	}

	if len(source) > maxSource {
		return nil, fmt.Errorf("source: %d bytes is above the %d byte limit", len(source), maxSource)
	}

	c, err := challenge.Find(id)
	if err != nil {
		return nil, err
	}

	report, err := challenge.Check(c, source, installedBuild())
	if err != nil {
		return nil, err
	}

	cases := make([]any, len(report.Cases))
	for i, r := range report.Cases {
		cases[i] = map[string]any{"input": r.Input, "expected": r.Expected, "got": r.Got, "passed": r.Passed, "error": r.Error}
	}

	return map[string]any{"passed": report.Passed, "cases": cases}, nil
}

func decodeInstall(msg js.Value) (runner.Command, map[string]any, error) {
	ids, err := stringArray(msg.Get("parts"), "parts")
	if err != nil {
		return nil, nil, err
	}

	b, err := catalog.Assemble(ids)
	if err != nil {
		return nil, nil, err
	}

	cmd := runner.Configure{ClockLimitHz: b.ClockHz, MemoryWords: b.RAMWords, Display: string(b.Display)}
	result := map[string]any{"clockHz": b.ClockHz, "ramWords": b.RAMWords, "display": string(b.Display)}

	return cmd, result, nil
}

// A build has one part per kind; a few more are allowed so a bad build gets a useful error.
const maxParts = 16

func stringArray(v js.Value, name string) ([]string, error) {
	if !js.Global().Get("Array").Call("isArray", v).Bool() {
		return nil, fmt.Errorf("%s: expected array, got %s", name, v.Type())
	}

	n := v.Length()
	if n > maxParts {
		return nil, fmt.Errorf("%s: %d entries is above the %d limit", name, n, maxParts)
	}

	list := make([]string, n)

	for i := range n {
		item := v.Index(i)
		if item.Type() != js.TypeString {
			return nil, fmt.Errorf("%s[%d]: expected string, got %s", name, i, item.Type())
		}

		list[i] = item.String()
	}

	return list, nil
}

func decodeLoadObject(msg js.Value) (runner.Command, error) {
	data, err := byteArray(msg.Get("data"), "data")
	if err != nil {
		return nil, err
	}

	return runner.LoadObject{Data: data}, nil
}

func decodeWatch(msg js.Value) (runner.Command, error) {
	start, err := integer(msg.Get("start"), "start", 0, maxWord)
	if err != nil {
		return nil, err
	}

	count, err := integer(msg.Get("count"), "count", 0, runner.MaxWatch)
	if err != nil {
		return nil, err
	}

	return runner.Watch{Start: uint32(start), Count: count}, nil
}

func decodeInput(msg js.Value) (runner.Command, error) {
	text, err := stringField(msg, "text")
	if err != nil {
		return nil, err
	}

	if len(text) > machine.MaxInput {
		return nil, fmt.Errorf("text: %d bytes is above the %d key limit", len(text), machine.MaxInput)
	}

	// A key is one byte in a device register, so only ASCII arrives unchanged.
	for i, r := range text {
		if r > unicode.MaxASCII {
			return nil, fmt.Errorf("text: %q at offset %d is not ASCII", r, i)
		}
	}

	return runner.Input{Text: text}, nil
}

func stringField(msg js.Value, name string) (string, error) {
	v := msg.Get(name)
	if v.Type() != js.TypeString {
		return "", fmt.Errorf("%s: expected string, got %s", name, v.Type())
	}

	return v.String(), nil
}

// JS numbers are doubles, so fractions, NaN and infinities have to be rejected explicitly
// instead of being silently truncated by Value.Int.
func integer(v js.Value, name string, lo, hi int) (int, error) {
	if v.Type() != js.TypeNumber {
		return 0, fmt.Errorf("%s: expected number, got %s", name, v.Type())
	}

	f := v.Float()
	if f != math.Trunc(f) || f < float64(lo) || f > float64(hi) {
		return 0, fmt.Errorf("%s: must be a whole number in %d..%d, got %s", name, lo, hi, strconv.FormatFloat(f, 'f', -1, 64))
	}

	return int(f), nil
}

func wordArray(v js.Value, name string) ([]uint32, error) {
	if !js.Global().Get("Array").Call("isArray", v).Bool() {
		return nil, fmt.Errorf("%s: expected array, got %s", name, v.Type())
	}

	n := v.Length()
	if n > lc3.MemoryWords {
		return nil, fmt.Errorf("%s: %d words do not fit in memory", name, n)
	}

	words := make([]uint32, n)
	for i := range words {
		w, err := integer(v.Index(i), fmt.Sprintf("%s[%d]", name, i), 0, maxWord)
		if err != nil {
			return nil, err
		}

		words[i] = uint32(w)
	}

	return words, nil
}

func byteArray(v js.Value, name string) ([]byte, error) {
	if !v.InstanceOf(js.Global().Get("Uint8Array")) {
		return nil, fmt.Errorf("%s: expected Uint8Array, got %s", name, v.Type())
	}

	data := make([]byte, v.Length())
	js.CopyBytesToGo(data, v)

	return data, nil
}
