//go:build js && wasm

package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"syscall/js"

	"github.com/dmytro-mar/project-competition/internal/catalog"
	"github.com/dmytro-mar/project-competition/internal/challenge"
	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/lc3/asm"
	"github.com/dmytro-mar/project-competition/internal/lc3/bios"
	"github.com/dmytro-mar/project-competition/internal/lc3/disasm"
	"github.com/dmytro-mar/project-competition/internal/machine"
	"github.com/dmytro-mar/project-competition/internal/runner"
)

const version = "0.16.0"

func main() {
	m := lc3.New()
	if err := bios.Install(m); err != nil {
		post(map[string]any{"type": "fatal", "error": err.Error()})
		return
	}

	hooks := runner.Hooks{
		LoadObject:  lc3.LoadObject,
		Disassemble: disasm.Instruction,
		Screen:      &runner.Screen{Start: lc3.VideoStart, Width: lc3.ScreenWidth, Height: lc3.ScreenHeight, Compose: lc3.ComposeScreen},
		Configure:   configure,
	}

	r := runner.New(m, hooks, publish)

	go r.Loop(context.Background(), runner.TickInterval)

	js.Global().Call("addEventListener", "message", js.FuncOf(func(_ js.Value, args []js.Value) any {
		handle(r, args[0].Get("data"))
		return nil
	}))

	post(map[string]any{"type": "ready", "version": version})

	// The Go runtime exits when main returns, which would invalidate the message handler.
	select {}
}

var displays = map[string]lc3.Display{
	string(catalog.Text):   lc3.TextDisplay,
	string(catalog.Mono):   lc3.MonoDisplay,
	string(catalog.Colour): lc3.ColourDisplay,
}

// installed is the build challenges are checked on; it follows every install the runner accepts.
var installed = struct {
	sync.Mutex
	build challenge.Build
}{build: challenge.Build{Display: lc3.ColourDisplay}}

func configure(m *machine.Machine, c runner.Configure) error {
	d, ok := displays[c.Display]
	if !ok {
		return fmt.Errorf("unknown display %q", c.Display)
	}

	lc3.SetRAM(m, c.MemoryWords)
	lc3.SetDisplay(m, d)

	installed.Lock()
	installed.build = challenge.Build{RAMWords: c.MemoryWords, Display: d}
	installed.Unlock()

	return nil
}

func installedBuild() challenge.Build {
	installed.Lock()
	defer installed.Unlock()

	return installed.build
}

// A panic here would kill the Go runtime and the emulator with it, so any bug in decoding
// is turned into an error reply instead.
func handle(r *runner.Runner, msg js.Value) {
	id := js.Null()

	defer func() {
		if p := recover(); p != nil {
			reply(id, fmt.Errorf("internal error: %v", p))
		}
	}()

	if msg.Type() != js.TypeObject {
		reply(id, fmt.Errorf("message must be an object, got %s", msg.Type()))
		return
	}

	id = msg.Get("id")

	cmd, result, err := decode(msg)
	if err != nil {
		reply(id, err)
		return
	}

	if cmd == nil {
		replyResult(id, result)
		return
	}

	kind := msg.Get("type").String()

	err = r.Submit(cmd, func(err error) {
		if err != nil {
			reply(id, fmt.Errorf("%s: %w", kind, err))
			return
		}

		replyResult(id, result)
	})
	if err != nil {
		reply(id, fmt.Errorf("%s: %w", kind, err))
	}
}

// Assembly errors are also sent one by one, so an editor can mark each offending line.
func reply(id js.Value, err error) {
	msg := map[string]any{"type": "reply", "id": id, "error": err.Error()}

	var errs asm.Errors
	if errors.As(err, &errs) {
		list := make([]any, len(errs))
		for i, e := range errs {
			list[i] = map[string]any{"line": e.Line, "message": e.Message}
		}

		msg["errors"] = list
	}

	post(msg)
}

func replyResult(id js.Value, result map[string]any) {
	msg := map[string]any{"type": "reply", "id": id}
	if result != nil {
		msg["result"] = result
	}

	post(msg)
}

// Snapshots go out as JSON text because js.ValueOf cannot convert Go structs or []uint32. The
// screen goes beside it as little-endian 16-bit words in a transferred buffer: as JSON a full
// screen would be about 80 KB of text to build and parse on every frame.
func publish(s runner.Snapshot) {
	data, err := json.Marshal(s)
	if err != nil {
		post(map[string]any{"type": "fatal", "error": err.Error()})
		return
	}

	msg := map[string]any{"type": "state", "snapshot": string(data)}

	if s.Screen == nil {
		post(msg)
		return
	}

	raw := make([]byte, 2*len(s.Screen))
	for i, w := range s.Screen {
		binary.LittleEndian.PutUint16(raw[2*i:], uint16(w))
	}

	screen := js.Global().Get("Uint8Array").New(len(raw))
	js.CopyBytesToJS(screen, raw)
	msg["screen"] = screen

	js.Global().Call("postMessage", msg, []any{screen.Get("buffer")})
}

func post(msg map[string]any) {
	js.Global().Call("postMessage", msg)
}
