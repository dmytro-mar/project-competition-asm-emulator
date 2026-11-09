# ASM Simulator

A browser game about building a computer and programming it in LC-3 assembly. The emulator is written in Go and compiled to WebAssembly.

## Requirements

- Go 1.22+
- GNU Make and a POSIX shell (on Windows, Git Bash provides both)
- `curl` and `unzip`/`tar`, used once to download golangci-lint

## Setup

```sh
make hooks
```

Enables the pre-commit hook in `.githooks/`, which runs `make lint` before every commit.

## Build

```sh
make build
```

This compiles `cmd/wasm` with `GOOS=js GOARCH=wasm` into `web/main.wasm` and copies the matching `wasm_exec.js` from your Go installation into `web/`.

## Run

```sh
make serve
```

Builds, then serves `web/` at http://localhost:8080. The page must be served over HTTP: browsers refuse to load `.wasm` from `file://`.

## Other targets

- `make test` runs the Go unit tests.
- `make lint` runs golangci-lint for both the native and the `js/wasm` build; the pinned version is downloaded into `bin/` on first use.
- `make clean` removes the build output.

## Architecture

```
page (main thread)                       Web Worker
──────────────────                       ──────────
web/main.js  ── uses ──►  web/emulator.js  ◄── postMessage ──►  web/worker.js → main.wasm (cmd/wasm)
                          (Promise per command,                  decodes and validates messages,
                           onState for snapshots)                hands commands to the runner
```

- `internal/machine` is the ISA-agnostic core (registers, memory, stepping, clock); `internal/lc3` implements the LC-3 on top of it.
- `internal/runner` owns the machine on a single goroutine. It applies queued commands and runs the CPU in short slices (clock-limited via `Advance`, or about 12 ms at unlimited speed), with a 4 ms idle gap after each slice so the worker can receive messages. It publishes a snapshot (state plus a watched memory range) after every command and at most every 16 ms while running.
- `cmd/wasm` is the only code that touches `syscall/js`. It rejects malformed messages with an error reply instead of panicking, so a bad call can never kill the emulator.

### Messages

| Page → worker | Fields |
|---|---|
| `load` | `origin`, `words` (array of 16-bit words) |
| `loadObj` | `data` (`Uint8Array` with an LC-3 `.obj` file) |
| `start`, `pause`, `step`, `reset` | — |
| `run` | `steps` |
| `setClock` | `hz` (0 means unlimited) |
| `watch` | `start`, `count`: memory range included in snapshots |

Every page message carries an `id`. The worker answers with `{type: "reply", id}` or `{type: "reply", id, error}`, sends `{type: "state", snapshot}` with a JSON snapshot, `{type: "ready", version}` once it has started, and `{type: "fatal", error}` if it cannot start or stops.
