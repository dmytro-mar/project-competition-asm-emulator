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
- `internal/lc3/bios` is the in-game OS, written in LC-3 assembly (see below).
- `internal/lc3/disasm` turns machine code back into assembly, and `internal/lc3/samples` holds the example programs (see below).
- `internal/runner` owns the machine on a single goroutine. It applies queued commands and runs the CPU in short slices (clock-limited via `Advance`, or about 12 ms at unlimited speed), with a 4 ms idle gap after each slice so the worker can receive messages. The ISA-specific parts it needs (loading object files, disassembling memory) are injected as `Hooks`. It publishes a snapshot (state plus a watched memory range and its disassembly) after every command and at most every 16 ms while running.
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
| `input` | `text`: ASCII keys for the keyboard queue |
| `samples` | — ; replies with `result: {samples: [{name, title, source}]}` |

Every page message carries an `id`. The worker answers with `{type: "reply", id, result?}` or `{type: "reply", id, error}`; assembly failures also carry `errors: [{line, message}]`. It sends `{type: "state", snapshot}` with a JSON snapshot (its `output` holds only the text printed since the previous snapshot), `{type: "ready", version}` once it has started, and `{type: "fatal", error}` if it cannot start or stops.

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
- `DRAW_PIXEL` is an extra alias for `TRAP x26`, this game's own trap.
- The programs in `internal/lc3/asm/testdata` assemble to the same `.obj` bytes as `lc3as`, the reference assembler from lc3tools; the `.obj` files there are its output.

## OS and devices

The worker boots with the OS from `internal/lc3/bios/os.asm` loaded at x0000. It is assembled from source at startup, so that file is the only copy. User programs start at their `.ORIG` (x3000 if nothing was loaded) and call the OS with `TRAP`:

| Vector | Alias | Does |
|---|---|---|
| x20 | `GETC` | waits for a key and returns it in R0, without echo |
| x21 | `OUT` | prints the character in R0 |
| x22 | `PUTS` | prints the string at R0, one character per word |
| x23 | `IN` | prints a prompt, reads a key, echoes it, returns it in R0 |
| x24 | `PUTSP` | prints the string at R0, two characters per word, low byte first |
| x25 | `HALT` | prints a newline and stops the machine |
| x26 | `DRAW_PIXEL` | sets pixel x = R0, y = R1 (128×124) to the colour in R2; off-screen pixels are ignored |

Routines keep R1–R6, and R0 unless it carries the result; `TRAP` itself overwrites R7. Any other vector prints `bad trap xNN` and halts. As in the reference VM there are no privilege levels or memory protection, so a program can overwrite the OS.

The routines reach the hardware through memory-mapped registers:

| Address | Register | Behaviour |
|---|---|---|
| xFE00 | KBSR | bit 15 is set while a key is waiting |
| xFE02 | KBDR | reading it takes the next key |
| xFE04 | DSR | always ready |
| xFE06 | DDR | writing it prints a character |
| xFFFE | MCR | clearing bit 15 halts the machine (cleanly, with no error) |
| xC000–xFDFF | video memory | 128×124 pixels, row by row; drawing it on screen comes with the canvas |

Keys typed on the page go to a queue in the machine's console; printed text is sent with the next snapshot. Reset clears both.

A program waiting for a key spins on KBSR, as on real hardware. When the keyboard is checked twice with no key and nothing written in between, the machine stops stepping until a key is typed (the snapshot's `waiting` flag), so a waiting program costs no CPU. A loop that checks the keyboard but also writes memory, like a game drawing frames, keeps running. Loading a program writes straight to RAM, so words that land on a device address never print or halt.

## Disassembler

`internal/lc3/disasm` has two views of the same decoding:

- `Instruction(addr, word)` is for the debugger: one word as text, with PC-relative operands shown as the address they reach (`BRnzp x3005`). Snapshots carry one line per watched word.
- `Source(origin, words, symbols)` writes a whole program as assembly. Branch, load and store targets inside the program get labels (the symbol name when known, else `L3005`), and targets outside it stay numeric offsets.

Code and data cannot be told apart from the words alone, so every word is written as the instruction it encodes, or as `.FILL` when no instruction does (the reserved opcode, `RTI`, `BR` without condition flags, and words with bits set in fields that must be zero). The guarantee is that assembling the output gives back exactly the same words; `FuzzSourceRoundTrip` checks it on random words.

## Sample programs

`internal/lc3/samples` embeds the example programs offered in the page's Sample picker. Each one is also a test: it must run to `HALT` with its expected output (and pixels, for the drawing) and survive a trip through the disassembler.

| Sample | Shows |
|---|---|
| Hello world | `PUTS` |
| Echo keys | `GETC` and `OUT` in a loop until Enter |
| Countdown loop | a counting loop and printing digits |
| Array sum | walking an array, printing a number in decimal |
| Factorial with subroutines | `JSR`/`RET`, saving R7 around nested calls and traps |
| Drawing pixels | `DRAW_PIXEL`: the screen's outline and a diagonal |
