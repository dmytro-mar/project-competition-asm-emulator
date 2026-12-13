# Technical documentation

For developers who want to understand, run or change ASM Simulator. Players start with the [product description](PRODUCT.md); everything else is linked from the [handover page](HANDOVER.md).

## Stack and why

| Part | Choice | Why |
|---|---|---|
| Emulator, assembler, OS loader, checker | Go 1.22, compiled to WebAssembly | One language for every piece that must agree on how the LC-3 behaves; fast enough to run 1 MHz in a browser; the same code is unit-tested natively with `go test`. |
| Threading | A Web Worker running the Go program | A busy CPU never blocks the page: typing, scrolling and Pause stay instant even in an endless loop. |
| In-game OS | LC-3 assembly (`internal/lc3/bios/os.asm`) | The OS is real code players can step into in the debugger, like the reference LC-3. |
| Page | Plain ES modules, no framework or bundler | A small UI with few moving parts; nothing to install or build for the page itself. |
| Editor | CodeMirror 6, vendored as one file | A real code editor (gutters, keymaps, decorations) without a package manager at runtime. |
| Graphics | Canvas, drawn at whole device pixels | Pixel art stays sharp at any display scaling; no image assets to load. |
| Tests | `go test`, Node's built-in test runner, headless Chrome over the DevTools protocol | No test framework dependencies; page tests drive the real page and the real `main.wasm`. |
| Lint | golangci-lint 2.15.0, pinned and checksum-verified, run by a pre-commit hook and CI | Style and bug checks on both the native and the `js/wasm` build. |
| Hosting | GitHub Pages, deployed by GitHub Actions | The game is static files; no server, accounts or database. |

## Architecture

```mermaid
flowchart LR
  subgraph Page["Page (main thread)"]
    main["main.js<br/>tabs, debugger, shop,<br/>challenges, saving"]
    editor["editor.js<br/>CodeMirror"]
    room["room.js<br/>pixel-art room + monitor"]
    shop["shop.js / save.js<br/>game rules, save format"]
    emu["emulator.js<br/>promise per message"]
    main --- editor & room & shop & emu
  end
  subgraph Worker["Web Worker: main.wasm (Go)"]
    decode["cmd/wasm<br/>decode + validate messages"]
    runner["runner<br/>single goroutine owns the machine,<br/>command queue, snapshots"]
    machine["machine<br/>ISA-agnostic core: memory,<br/>clock, console, breakpoints"]
    lc3["lc3<br/>CPU, devices, video, popup"]
    os["bios<br/>OS in LC-3 assembly"]
    tools["asm, disasm, samples,<br/>catalog, challenge"]
    decode --> runner --> machine --> lc3
    lc3 --- os
    decode --> tools
  end
  emu <-- "postMessage:<br/>commands / replies, snapshots, screen" --> decode
  shop <--> storage[("localStorage")]
```

The page never touches emulator state directly. It sends plain-data messages; the worker validates each one, turns it into a runner command, and the runner, the only owner of the machine, applies it between slices of CPU time and publishes snapshots back. Checking a challenge does not go through the runner: it builds fresh machines of its own, so it never disturbs the program on the Computer screen.

## Folder layout

| Path | What is there |
|---|---|
| `cmd/wasm` | The WebAssembly entry point: message decoding, replies, the only code that uses `syscall/js` |
| `cmd/serve` | A tiny static file server for `make serve` |
| `internal/machine` | The ISA-agnostic core: registers, memory, stepping, clock, console, breakpoints |
| `internal/runner` | The single owner of the machine: commands, timing, snapshots, configuration |
| `internal/lc3` | The LC-3 CPU, memory-mapped devices, video memory, popup overlay, `.obj` loading |
| `internal/lc3/asm`, `disasm`, `bios`, `samples` | Assembler, disassembler, the in-game OS, the sample programs |
| `internal/catalog` | PC parts (`catalog.json`) and what each one does to the emulator |
| `internal/challenge` | Challenges (`challenges.json`, `starters/`), the checker, reference solutions in `testdata/` |
| `web` | The page: HTML, CSS, JS modules, vendored CodeMirror and font; `make build` adds `main.wasm` and `wasm_exec.js` |
| `test/web` | Node tests: protocol tests against `main.wasm`, rule tests, headless-browser page tests, screenshot scripts |
| `tools/codemirror` | The pinned CodeMirror build that produces `web/vendor/codemirror.js` |
| `scripts`, `.githooks`, `.github/workflows` | Lint installer, pre-commit hook, CI and deployment |

## Data

- **Machine state** lives only in the worker. Memory is 65,536 words of 16 bits; user programs live from x3000 up to the end of the installed RAM, the OS below x3000, video memory at xC000 (128×124 words), device registers from xFE00.
- **Parts** (`internal/catalog/catalog.json`): `{id, kind, name, price, requires, description}` plus one effect (`clockHz`, `words` or `display`). See [Parts catalog](#parts-catalog).
- **Challenges** (`internal/challenge/challenges.json`): `{id, title, task, reward, needsPixels?, cases: [{input?, output? | square?}]}` with starter code in `starters/<id>.asm`. See [Challenges](#challenges).
- **Game state** (page, `web/shop.js`): `{money, owned: Set, installed: {cpu, ram, monitor}, solved: Set}`.
- **Save** (`localStorage["asm-simulator-save"]`, `web/save.js`):

  ```json
  {
    "version": 1,
    "money": 160,
    "owned": ["cpu-100hz", "ram-4k", "monitor-text", "cpu-1khz"],
    "installed": { "cpu": "cpu-1khz", "ram": "ram-4k", "monitor": "monitor-text" },
    "solved": ["two-lines"],
    "drafts": { "stairs": "; my attempt ..." },
    "source": "; the editor's text ..."
  }
  ```

  Restoring checks every field against the current catalog and challenges; anything invalid discards the save with a notice instead of loading a state the rules forbid.
- **Messages** between page and worker are listed under [Messages](#messages).

## Key decisions and trade-offs

- **One owner for the machine.** All changes go through the runner's queue, so there are no locks around emulator state and Pause is just another command applied before the next slice. The price is that every request is asynchronous on the page.
- **Instructions are executed straight from the word.** There is no decode step or instruction type: one switch on the opcode bits. It is the fastest path in Go/wasm and keeps the CPU in one readable function; the disassembler decodes separately for display.
- **The OS is LC-3 code, not Go.** Slower than native traps, but players can step into `PUTS` and read it, and it behaves like the reference VM.
- **Popups are an overlay, not pixels.** The OS writes character codes into a small text plane the display draws over video memory, so text never destroys the picture and printing costs a few instructions per character instead of hundreds.
- **Parts change real hardware.** RAM size, display model and CPU speed are enforced in the emulator, not only shown in the UI, so a program that needs more memory genuinely fails on a small build.
- **Checks run on fresh machines with a step limit.** Every case starts clean, so cases cannot help each other, and an endless loop fails after 2,000,000 instructions instead of hanging. Programs may only load into installed user RAM, which closes the trick of loading into the OS area to avoid buying RAM.
- **No backend.** Progress lives in the browser. It keeps hosting free and the game private, but saves do not move between devices and can be edited by a determined player (restoring still enforces the rules).
- **Vendored, pinned dependencies.** CodeMirror and the font are committed; golangci-lint is pinned and checksum-verified. The page has no runtime dependency on a CDN.

## How it was tested

- **Go unit tests** (`make test`): every LC-3 instruction, devices and popups, the assembler (byte-for-byte against the reference `lc3as` output, plus a fuzz test), the disassembler (round-trip fuzz test), every OS trap, every sample program's output, the runner's timing, breakpoints and configuration, the parts catalog, and every challenge with a correct and a wrong solution.
- **Protocol tests** (`test/web/worker.test.mjs`): the real `main.wasm` in Node behind a fake worker scope: every message, malformed input, assembly errors, installs, checks, loading outside user RAM, and pausing a full-speed endless loop.
- **Rule tests** (`shop.test.mjs`, `save.test.mjs`, `parts-art.test.mjs`): buying, installing, rewards paid once, saves that round-trip and saves that must be refused, sprites that fit the palette.
- **Page tests** (headless Chrome over the DevTools protocol): editing, highlighting, assembling, breakpoints, the debugger, the monitor and keyboard, the shop, challenges and rewards, saving across reloads, damaged saves, reset; the room layout at 28 window sizes from phones to desktops.
- **CI** (`.github/workflows/pages.yml`) runs lint, the Go tests, the build and all Node tests on every pull request and push, and deploys `main` to GitHub Pages only when all of them pass.
- **Browsers:** the automated page tests run in headless Chrome at desktop and phone sizes. The game was also used during development in Zen (Firefox-based); a full Firefox pass of every scenario is listed under known limitations in the [handover page](HANDOVER.md).

## Packages in detail

- `internal/machine` is the ISA-agnostic core (registers, memory, stepping, clock); `internal/lc3` implements the LC-3 on top of it, executing each instruction word directly from its opcode bits.
- `internal/lc3/asm` is the LC-3 assembler (see below).
- `internal/lc3/bios` is the in-game OS, written in LC-3 assembly (see below).
- `internal/lc3/disasm` turns machine code back into assembly, and `internal/lc3/samples` holds the example programs (see below).
- `internal/runner` owns the machine on a single goroutine. It applies queued commands and runs the CPU in short slices (clock-limited via `Advance`, or about 12 ms at unlimited speed), with a 4 ms idle gap after each slice so the worker can receive messages. The ISA-specific parts it needs (loading object files, disassembling memory) are injected as `Hooks`. It publishes a snapshot (state plus a watched memory range and its disassembly) after every command and at most every 16 ms while running. When the ISA describes a framebuffer (`Hooks.Screen`), a snapshot also carries its words, with whatever the ISA's `Compose` lays over them (the LC-3's popup), but only when they changed since the last one. A `Configure` command installs a build: the runner caps the clock itself and hands memory size and display model to the ISA's `Hooks.Configure`. Running (`start` or `run`) stops before an instruction with a breakpoint and publishes at once, with `state.breakpoint` set; running again first executes that instruction, so it moves on. Stepping ignores breakpoints.
- `cmd/wasm` is the only code that touches `syscall/js`. It rejects malformed messages with an error reply instead of panicking, so a bad call can never kill the emulator.

### Messages

| Page → worker | Fields |
|---|---|
| `load` | `origin`, `words` (array of 16-bit words) |
| `loadObj` | `data` (`Uint8Array` with an LC-3 `.obj` file) |
| `loadAsm` | `source` (LC-3 assembly text); replies with `result: {origin, length, symbols, lines}`, where `lines[i]` is the source line of word `origin + i` |
| `start`, `pause`, `step`, `reset` | — |
| `run` | `steps` |
| `setClock` | `hz` (0 means unlimited); capped at the installed CPU's speed once parts are installed |
| `watch` | `start`, `count`: memory range included in snapshots |
| `input` | `text`: ASCII keys for the keyboard queue |
| `setBreakpoints` | `addresses`: every breakpoint, replacing the previous set |
| `samples` | — ; replies with `result: {samples: [{name, title, source}]}` |
| `catalog` | — ; replies with `result: {parts: [{id, kind, name, price, requires, clockHz \| words \| display}]}` |
| `install` | `parts`: one part id per kind (cpu, ram, monitor); replies with `result: {clockHz, ramWords, display}` |
| `challenges` | replies with `result: {challenges: [{id, title, task, reward, starter}]}` |
| `check` | `challenge` (an id), `source`; runs it against the challenge's cases on the installed RAM and monitor and replies with `result: {passed, cases: [{input, expected, got, passed, error}]}`, or assembly `errors` |

Every page message carries an `id`. The worker answers with `{type: "reply", id, result?}` or `{type: "reply", id, error}`; assembly failures also carry `errors: [{line, message}]`. It sends `{type: "state", snapshot, screen?}` with a JSON snapshot (its `output` holds only the text printed since the previous snapshot) and, when video memory changed, `screen`: a transferred `Uint8Array` of the 128×124 words as the display shows them (with the popup laid over video memory) as little-endian 16-bit values, since a full screen as JSON would be about 80 KB of text per frame; `{type: "ready", version}` once it has started, and `{type: "fatal", error}` if it cannot start or stops.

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
| xFE08 | OVCR | popup control: bit 15 shows the popup, bit 14 hides it once the program reads a key from KBDR |
| xFE0A | VDSR | display status: bit 15 if the display can draw pixels, bit 14 once a program has written video memory since reset |
| xFE10–xFE87 | popup text | 4 lines of 30 character codes, drawn by the display's built-in 3×5 font |
| xFFFE | MCR | clearing bit 15 halts the machine (cleanly, with no error) |
| xC000–xFDFF | video memory | 128×124 pixels, row by row, one 15-bit RGB colour each (`x7FFF` white, `x7C00` red, `x03E0` green, `x001F` blue) |

Keys typed on the page go to a queue in the machine's console; printed text is sent with the next snapshot. Reset clears both, blanks video memory, closes the popup and loads the OS again, in case a program wrote over it.

#### Popups

Once a program has drawn (VDSR bit 14), everything it prints also goes into a popup over the bottom 27 rows of the screen, so text does not cover the picture. The OS keeps the cursor: it wraps long lines, scrolls when the 4 lines are full, and holds back a newline until the next character, so text ending in one leaves no empty line. The popup closes when the program takes a key, whether through `GETC` or by reading KBDR itself, and the next printed text opens a fresh one. Every character still goes to DDR, so the page's log keeps all of it.

The popup is an overlay, like a hardware text plane: the display draws it over video memory from character codes, and it is never written into video memory. A program that keeps drawing under an open popup, or reads its own pixels back, sees only its own picture. The OS writes character codes rather than glyph pixels because drawing a 3×5 glyph bit by bit costs hundreds of instructions per character, which at 1 kHz would take seconds per line.

A text-only display (`lc3.SetDisplay(m, lc3.TextDisplay)`, for cheaper models) clears VDSR bit 15 and never sets bit 14, so all output stays on the terminal.

A program waiting for a key spins on KBSR, as on real hardware. When the keyboard is checked twice with no key and nothing written in between, the machine stops stepping until a key is typed (the snapshot's `waiting` flag), so a waiting program costs no CPU. A loop that checks the keyboard but also writes memory, like a game drawing frames, keeps running. Loading a program writes straight to RAM, so words that land on a device address never print or halt.

## Page

The page has four screens, switched by the tabs at the top; the emulator keeps running behind whichever is hidden.

- **Workbench**: the code editor and the debugger.
- **Computer**: the in-game monitor showing the program's console output, and the keyboard field that feeds the LC-3 keyboard.
- **Challenges**: the coding tasks that pay rewards.
- **Shop**: buying and installing PC parts.

Everything is drawn as pixel art in the five-colour palette from [coolors.co/f7f0f5-decbb7-8f857d-5c5552-433633](https://coolors.co/f7f0f5-decbb7-8f857d-5c5552-433633), defined as `--c0`…`--c4` in `web/style.css`. `web/pixel.js` picks one pixel size `k` (a whole number of device pixels) for both the frames (`--px`) and the 11-pixel font grid (`--text`), so everything stays sharp at any display scaling. `k` is the largest size at which the text columns each panel needs still fit the window. The editor and debugger sit side by side, filling the window, only when that fits at a readable size; otherwise they stack. The Computer screen's monitor grows to the space left by the window height. The font is [Departure Mono](https://departuremono.com) (SIL OFL), whose glyphs sit on an 11 px grid.

### Editor

`web/editor.js` builds a [CodeMirror 6](https://codemirror.net) editor:

- LC-3 highlighting from `web/lc3-syntax.js`, which follows the assembler's lexer.
- Line numbers and VS Code key bindings; Ctrl/Cmd+Enter or Ctrl/Cmd+S assembles.
- Assembly errors are marked on their lines (highlight, gutter marker, message on hover) and listed below the editor; clicking one jumps to its line.
- Breakpoints: click a line number, or press F9 on a line; the number turns into a filled tag. They move with their lines while you edit and are cleared when new source is loaded. A breakpoint on a line without an instruction or data (a comment, a lone label, or any line before the program is assembled) can never be reached, so its tag is hollow.
- The line of the instruction at the PC is highlighted, and the editor scrolls to it when the program stops somewhere new. It follows a running program only at 100 Hz or slower; faster, many instructions run between two frames, so it is hidden until the program stops. Inside an OS routine the calling line (e.g. `OUT`) stays highlighted.
- The editor keeps the address of each assembled line, moving with the text, so breakpoints and the highlight still point at the program in memory after edits until the next assembly.

### Debugger

- **Run/Pause** runs at the chosen clock speed (10 Hz up to the installed CPU's speed, see [Shop tab](#shop-tab)) until a breakpoint, `HALT`, an error, or Pause. **Step** executes one instruction; **Reset** restarts the loaded program.
- The status line says why the program stopped, e.g. `Stopped at breakpoint (line 12)`, with instruction and cycle counts.
- Registers R0–R7, the PC and the NZP flags update live.
- The memory view shows the program with its disassembly after assembling, and `>` marks the PC. Type an address (`xFE00`, `0xC000` or `3000`) to show 64 words from there, such as the stack, the device registers or video memory, or press **PC** to jump to the instruction being executed.

CodeMirror is vendored as one file, `web/vendor/codemirror.js`, so the page needs no package manager or CDN. To update it, change the pinned versions in `tools/codemirror/package.json`, then run `npm install` and `npm run build` there.

### Screen

The monitor shows video memory on a canvas under the console text, like a terminal over a framebuffer. Once the screen has been drawn on, the console text is hidden, since the program's text then shows in the OS's popups; the **Log** button beside the keyboard lays the full log over the picture. The canvas has one pixel per LC-3 pixel and is scaled by CSS to the monitor's display, where each one is a whole number of device pixels, so the pixel art stays sharp. Colours are shown as they are, except black (`x0000`), which is the display's own dark palette colour, so an untouched screen matches the room. The page draws at most once per animation frame, and only when the screen changed. Type into the Keyboard field below the monitor to send keys to the program.

### Shop tab

The **Shop** tab shows every part in the catalog as a card, grouped by kind: its pixel-art picture, name, effect, a short description and one action: **Installed** (the card is framed), **Install** for a part already owned, **Buy $N** for the next tier (disabled while the money is short), or which part it needs first. A part whose previous tier is not owned yet is dimmed and its picture shows only as a silhouette. Buying takes the money and installs the part at once; owned parts can be swapped back for free. The balance shows in the header on every tab.

A new player starts with $100, enough for a first upgrade, and the free starters: a 100 Hz CPU, 4K words of RAM and a text terminal. More money comes only from [challenges](#challenges-tab); the starting money and all rewards ($2,250) cover every part ($2,220), which `test/web/shop.test.mjs` checks against the data files. Page tests that need the top parts get money through `window.asmSimulator.giveMoney`.

Progress (money, owned and installed parts, solved challenges, each challenge's draft and the editor text) is saved in `localStorage` after every change, and typing is saved half a second after it pauses. `web/save.js` turns the game into JSON and back; restoring checks every field against the current catalog and challenges, so a save that is damaged, from another version or edited by hand is ignored with a notice and the game starts fresh. When storage is blocked (some private windows), the game runs without saving. **Reset progress** in the Shop deletes the save after asking.

Descriptions live in `internal/catalog/catalog.json` with the rest of each part. Pictures are 24x24 sprites in `web/parts-art.js`, in the room's palette; `web/sprite.js` draws them and the room's props, each sprite pixel on a whole number of device pixels. `test/web/parts-art.test.mjs` checks that every catalog part has a picture that fits and uses only the palette.

The game state (money, owned parts, the installed part of each kind, solved challenges) is plain data in `web/shop.js`, with its rules as plain functions (`buy`, `install`, `buyBlocker`, `claimReward`) that `test/web/shop.test.mjs` runs without a browser. `main.js` sends the installed build to the worker with `install` after every change. Page tests that need better parts get them the way a player would, through `test/web/game.mjs`.

### Challenges tab

The **Challenges** tab has a card per task with its reward. **Start** puts the challenge's starter code in the editor (or the draft left there last time) and shows a bar with **Check** and **Leave**. Check assembles the program, which marks any errors and loads it for the debugger, then runs it against the test cases and lists each one as ✓ or ✗ with what was expected and what was got, newlines shown as ⏎. The first pass pays the reward; later passes say it is already paid, and the card shows Solved.

### Monitor room

The Computer screen is a pixel-art room drawn by `web/room.js` on one canvas: a wall carpet behind the monitor, a rubber duck on it, and cacti, a tea glass, a mug, floppies, a lamp and a pile of books on the desk. The props use the palette plus four muted accents.

- **The monitor comes first.** The room picks the largest display scale (device pixels per emulated pixel) at which the props still fit and the monitor takes more than half of the room. One LC-3 display pixel is always a whole number of device pixels, so nothing on the display is lost or blurred. The console text sits over the display on that grid: Departure Mono at 11 display pixels, an 18 × 11 character terminal.
- **Props grow with the monitor.** They use their own room pixel, also a whole number of device pixels, kept at a half to a third of a display pixel (a quarter where a wide, short window needs it to keep the monitor dominant), and never under about two thirds of a CSS pixel. Windows too small for that keep the props at their smallest readable size and shrink the display instead.
- **Layouts.** The room fills the space between the header and the keyboard field and arranges the props in one of three ways: on both sides of the monitor (wide), beside it and along a deeper desk (side), or in two rows in front of it (tall). It is laid out for the monitor that is installed, so a 16:9 model fits too.

`test/web/room.test.mjs` checks this at 28 window sizes (`test/web/screens.mjs`), with the LC-3 and a 16:9 monitor: phones, tablets, laptops and desktops in both orientations, each also split-screen. `node test/web/shoot-room.mjs <dir>` saves a screenshot of each.

### Page tests

`make test-web` runs `test/web` with Node 22+: protocol tests against `main.wasm` in a fake worker, tokenizer tests, and page tests that drive a headless Chrome or Edge over the DevTools protocol (skipped when neither is installed). `node test/web/shoot.mjs <dir>` saves screenshots at desktop and phone sizes.

## Parts catalog

The PC parts a player can buy are listed in `internal/catalog/catalog.json`, embedded in the build, so prices and tiers can be changed without touching code. Each part has an `id`, a `kind`, a `name`, a `price`, a `requires` (the previous tier of the same kind, which sets the unlock order) and one effect:

| Kind | Parts | Effect |
|---|---|---|
| cpu | Abacus 100 (100 Hz), Tick 1K, Tock 10K, Pulse 100K, Turbo 1M | `clockHz`: the fastest the clock may run |
| ram | 4K, 8K, 16K, 36K words | `words`: user memory installed from x3000 (36K reaches xBFFF, just below video memory) |
| monitor | Text terminal, Mono screen, Colour screen | `display`: `text`, `mono` or `colour` |

The loader rejects unknown kinds or fields, parts without exactly their kind's effect, duplicate ids, requirements that are missing, of another kind or circular, and any kind without exactly one free starter (the part a new player begins with).

What the parts do to the emulator:

- **CPU:** the runner clamps every clock request, including "unlimited", to the CPU's speed. Unlimited is only available before any parts are installed, for development and tests.
- **RAM:** reading, writing or running user memory beyond the installed RAM halts the machine with `no RAM at x5000: only 8192 words (x3000-x4FFF) are installed`. Loading a program that does not fit fails up front. The OS area below x3000 and everything from xC000 up are always present, but programs may only load into installed user RAM (x3000 up to the end of the RAM): one loaded over the OS would get memory without buying RAM and could rewrite the traps, so it is refused as `outside user RAM`. The OS itself loads through `lc3.LoadSystem`, which skips that check.
- **Monitor:** a text terminal has no video memory (writes are ignored and reads give 0); VDSR reports no graphics, so the OS never opens popups and all output stays on the screen. A mono screen shows every lit pixel in the palette's light colour. A colour screen shows 15-bit colour.

## Challenges

`internal/challenge/challenges.json` lists the tasks: an id, title, task text, reward and test cases, with starter code in `starters/<id>.asm`. A case types its `input` on the keyboard, runs the program to HALT and checks either the printed `output` (trailing newlines ignored, since HALT ends the line itself) or a `square` of one colour on an otherwise black screen.

| Challenge | Checks | Reward |
|---|---|---|
| Two lines | prints `Hello,` and `World!` on two lines | $100 |
| Stairs | prints `1`, `22`, `333`, `4444`, `55555` on five lines (a loop in a loop) | $200 |
| Add two digits | reads two digits with GETC, prints their sum | $250 |
| Shout | echoes a line in uppercase | $350 |
| Reverse | prints a word backwards | $500 |
| Red square | draws a 10x10 red square at (20, 30) | $750 |

`challenge.Check` runs each case on a fresh machine with the OS and the player's installed RAM and monitor, never the one on the Computer screen, so checking does not disturb a running program. The clock is left out: checks run as fast as they can. A case fails when the result differs, the program stops with an error, waits for a key after the input runs out, or runs past 2,000,000 instructions. A challenge marked `needsPixels` fails on a text terminal. The loader rejects duplicate ids, missing text, rewards of 0 or less, cases that check nothing or a square off the screen, and starters that are missing or do not assemble. `testdata/` has a correct and a wrong solution for every challenge, and the tests check that each passes or fails as it should, and that no starter passes untouched.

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
| Keyboard paint | polling KBSR/KBDR directly to move a pen with W/A/S/D, `GETC` to pick a colour, drawing its trail |
| Bouncing ball | writing and reading video memory directly: walls drawn with `STR`, a ball that checks the pixels around it with `LDR` and bounces off anything lit, never off the help popup over it; Q stops it (best at 1 MHz) |
