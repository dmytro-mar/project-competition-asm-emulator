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

- `internal/machine` is the ISA-agnostic core (registers, memory, stepping, clock); `internal/lc3` implements the LC-3 on top of it, executing each instruction word directly from its opcode bits.
- `internal/lc3/asm` is the LC-3 assembler (see below).
- `internal/runner` owns the machine on a single goroutine. It applies queued commands and runs the CPU in short slices (clock-limited via `Advance`, or about 12 ms at unlimited speed), with a 4 ms idle gap after each slice so the worker can receive messages. It publishes a snapshot (state plus a watched memory range) after every command and at most every 16 ms while running.
- `cmd/wasm` is the only code that touches `syscall/js`. It rejects malformed messages with an error reply instead of panicking, so a bad call can never kill the emulator.

### Messages

| Page → worker | Fields |
|---|---|
| `load` | `origin`, `words` (array of 16-bit words) |
| `loadObj` | `data` (`Uint8Array` with an LC-3 `.obj` file) |
| `loadAsm` | `source` (LC-3 assembly text); replies with `result: {origin, length, symbols}` |
| `start`, `pause`, `step`, `reset` | — |
| `run` | `steps` |
| `setClock` | `hz` (0 means unlimited) |
| `watch` | `start`, `count`: memory range included in snapshots |

Every page message carries an `id`. The worker answers with `{type: "reply", id, result?}` or `{type: "reply", id, error}`; assembly failures also carry `errors: [{line, message}]`. It sends `{type: "state", snapshot}` with a JSON snapshot, `{type: "ready", version}` once it has started, and `{type: "fatal", error}` if it cannot start or stops.

## Assembler

`internal/lc3/asm` turns LC-3 assembly into machine code in two passes: the first assigns addresses and collects labels, the second encodes every line with labels resolved, so labels can be used before they are defined.

```go
prog, err := asm.Assemble(source)
// prog.Origin, prog.Words, prog.Symbols, prog.Lines (source line of each word)
// prog.Object() returns the .obj format that lc3.LoadObject reads
```

- Instructions: `ADD`, `AND`, `NOT`, `BR` with any of `n`/`z`/`p` (plain `BR` always branches), `JMP`, `RET`, `JSR`, `JSRR`, `LD`, `LDI`, `LDR`, `LEA`, `ST`, `STI`, `STR`, `TRAP`, and the trap aliases `GETC`, `OUT`, `PUTS`, `IN`, `PUTSP`, `HALT`. `RTI` is rejected because this LC-3 has no privilege levels.
- Directives: `.ORIG` (exactly one, first), `.FILL` (number or label), `.BLKW n`, `.STRINGZ "text"` (escapes `\n \t \r \0 \" \\`), `.END` (anything after it is ignored).
- Numbers: `#10`, `#-5`, `10`, `x3000`. A word made of `x` and hex digits is always a number, as in `lc3as`.
- Instruction names, directives, registers and labels are case-insensitive; operand commas are optional.
- Every error is reported with its line number, all of them at once; invalid input never panics (checked by `FuzzAssemble`).
- The programs in `internal/lc3/asm/testdata` assemble to the same `.obj` bytes as `lc3as`, the reference assembler from lc3tools; the `.obj` files there are its output.
