//go:build js && wasm

package main

import "syscall/js"

const version = "0.1.0"

func main() {
	emulator := js.Global().Get("Object").New()
	emulator.Set("version", js.FuncOf(func(js.Value, []js.Value) any {
		return version
	}))
	js.Global().Set("emulator", emulator)

	// The Go runtime exits when main returns, which would invalidate every exported callback.
	select {}
}
