//go:build js && wasm

package main

import (
	"encoding/json"
	"fmt"
	"syscall/js"
	"time"

	"github.com/dmytro-mar/project-competition/internal/lc3"
)

const version = "0.3.0"

func main() {
	m := lc3.New()

	emulator := js.Global().Get("Object").New()

	export(emulator, "version", func([]js.Value) (any, error) {
		return version, nil
	})

	export(emulator, "load", func(args []js.Value) (any, error) {
		if err := expectArgs(args, js.TypeNumber, js.TypeObject); err != nil {
			return nil, err
		}

		words := make([]uint32, args[1].Length())
		for i := range words {
			words[i] = uint32(args[1].Index(i).Int())
		}

		return nil, m.Load(uint32(args[0].Int()), words)
	})

	export(emulator, "loadObj", func(args []js.Value) (any, error) {
		if err := expectArgs(args, js.TypeObject); err != nil {
			return nil, err
		}

		data := make([]byte, args[0].Length())
		js.CopyBytesToGo(data, args[0])

		return lc3.LoadObject(m, data)
	})

	export(emulator, "step", func([]js.Value) (any, error) {
		_ = m.Step()
		return nil, nil
	})

	export(emulator, "run", func(args []js.Value) (any, error) {
		if err := expectArgs(args, js.TypeNumber); err != nil {
			return nil, err
		}

		n, _ := m.Run(args[0].Int())

		return n, nil
	})

	export(emulator, "setClock", func(args []js.Value) (any, error) {
		if err := expectArgs(args, js.TypeNumber); err != nil {
			return nil, err
		}

		if args[0].Float() < 0 {
			return nil, fmt.Errorf("clock speed must not be negative")
		}

		m.ClockHz = uint64(args[0].Float())

		return nil, nil
	})

	export(emulator, "advance", func(args []js.Value) (any, error) {
		if err := expectArgs(args, js.TypeNumber); err != nil {
			return nil, err
		}

		n, _ := m.Advance(time.Duration(args[0].Float() * float64(time.Millisecond)))

		return n, nil
	})

	export(emulator, "reset", func([]js.Value) (any, error) {
		m.Reset()
		return nil, nil
	})

	export(emulator, "state", func([]js.Value) (any, error) {
		return toJSON(m.State())
	})

	export(emulator, "memory", func(args []js.Value) (any, error) {
		if err := expectArgs(args, js.TypeNumber, js.TypeNumber); err != nil {
			return nil, err
		}

		return toJSON(m.ReadRange(uint32(args[0].Int()), args[1].Int()))
	})
	js.Global().Set("emulator", emulator)

	// The Go runtime exits when main returns, which would invalidate every exported callback.
	select {}
}

// Errors are returned as JS Error values rather than thrown: a panic inside js.FuncOf
// kills the Go runtime and every other exported function with it.
func export(target js.Value, name string, fn func(args []js.Value) (any, error)) {
	target.Set(name, js.FuncOf(func(_ js.Value, args []js.Value) any {
		result, err := fn(args)
		if err != nil {
			return js.Global().Get("Error").New(fmt.Sprintf("%s: %v", name, err))
		}

		return result
	}))
}

func expectArgs(args []js.Value, types ...js.Type) error {
	if len(args) < len(types) {
		return fmt.Errorf("expected %d arguments, got %d", len(types), len(args))
	}

	for i, t := range types {
		if args[i].Type() != t {
			return fmt.Errorf("argument %d: expected %s, got %s", i, t, args[i].Type())
		}
	}

	return nil
}

func toJSON(v any) (any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	return string(data), nil
}
