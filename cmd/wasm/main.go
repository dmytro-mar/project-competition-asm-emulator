//go:build js && wasm

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"syscall/js"

	"github.com/dmytro-mar/project-competition/internal/lc3"
	"github.com/dmytro-mar/project-competition/internal/machine"
	"github.com/dmytro-mar/project-competition/internal/runner"
)

const version = "0.4.0"

func main() {
	r := runner.New(lc3.New(), loadObject, publish)

	go r.Loop(context.Background(), runner.TickInterval)

	js.Global().Call("addEventListener", "message", js.FuncOf(func(_ js.Value, args []js.Value) any {
		handle(r, args[0].Get("data"))
		return nil
	}))

	post(map[string]any{"type": "ready", "version": version})

	// The Go runtime exits when main returns, which would invalidate the message handler.
	select {}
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

	cmd, err := decode(msg)
	if err != nil {
		reply(id, err)
		return
	}

	kind := msg.Get("type").String()

	err = r.Submit(cmd, func(err error) {
		if err != nil {
			err = fmt.Errorf("%s: %w", kind, err)
		}

		reply(id, err)
	})
	if err != nil {
		reply(id, fmt.Errorf("%s: %w", kind, err))
	}
}

func loadObject(m *machine.Machine, data []byte) error {
	_, err := lc3.LoadObject(m, data)
	return err
}

func reply(id js.Value, err error) {
	msg := map[string]any{"type": "reply", "id": id}
	if err != nil {
		msg["error"] = err.Error()
	}

	post(msg)
}

// Snapshots go out as JSON text because js.ValueOf cannot convert Go structs or []uint32.
func publish(s runner.Snapshot) {
	data, err := json.Marshal(s)
	if err != nil {
		post(map[string]any{"type": "fatal", "error": err.Error()})
		return
	}

	post(map[string]any{"type": "state", "snapshot": string(data)})
}

func post(msg map[string]any) {
	js.Global().Call("postMessage", msg)
}
