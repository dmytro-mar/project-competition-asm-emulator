# ASM Simulator

A browser game where you build a retro PC and program it in real LC-3 assembly: write code, pass coding challenges to earn money, buy faster CPUs, more RAM and better monitors, and watch your programs run on a pixel-art computer. The emulator is written in Go and runs in the browser as WebAssembly, with nothing to install.

**Play:** https://dmytro-mar.github.io/project-competition-asm-emulator/ · **Start here:** [handover page](docs/HANDOVER.md)

![The Computer screen running the drawing sample](docs/img/computer.png)

## Documentation

| Document | For |
|---|---|
| [Handover](docs/HANDOVER.md) | The entry page: links, a 2-minute tour, what is tested, known limitations |
| [Product](docs/PRODUCT.md) | Players: the concept, rules, parts and prices, challenges |
| [Technical](docs/TECHNICAL.md) | Developers: stack, architecture, data, decisions, testing, every package in detail |
| [Economy](docs/ECONOMY.md) | The in-game economy and how the game could make money |

## Run it locally (about 10 minutes)

You need:

- Go 1.22 or newer
- GNU Make and a POSIX shell (on Windows, Git Bash provides both)
- Node 22 or newer, only for the page tests
- `curl` and `unzip`/`tar`, used once to download golangci-lint

```sh
git clone git@github.com:dmytro-mar/project-competition-asm-emulator.git
cd project-competition-asm-emulator
make serve
```

`make serve` compiles `cmd/wasm` into `web/main.wasm`, copies the matching `wasm_exec.js` from your Go installation, and serves `web/` at http://localhost:8080. Open that address in a browser. The page must be served over HTTP: browsers refuse to load `.wasm` from `file://`.

To work on the code, also run `make hooks` once: it enables the pre-commit hook that runs the linter.

## Tests

```sh
make test       # Go unit tests
make test-web   # builds, then runs the Node tests in test/web against the real main.wasm
make lint       # golangci-lint for the native and the js/wasm build
```

`make test-web` needs Node 22+. Its page tests drive a headless Chrome or Edge and are skipped when neither is installed. CI runs all of these on every pull request and deploys `main` to GitHub Pages when they pass. [How it was tested](docs/TECHNICAL.md#how-it-was-tested) describes what each suite covers.

## Folder layout

| Path | What is there |
|---|---|
| `cmd/wasm` | The WebAssembly entry point and the page–worker message protocol |
| `internal/machine`, `internal/runner` | The ISA-agnostic machine core and its single-goroutine owner |
| `internal/lc3` | The LC-3: CPU, devices, video, assembler (`asm`), disassembler (`disasm`), OS (`bios`), samples |
| `internal/catalog`, `internal/challenge` | PC parts and their effects; challenges and the checker |
| `web` | The page: HTML, CSS, JS modules, vendored CodeMirror and font |
| `test/web` | Node and headless-browser tests |
| `docs` | Handover, product, technical and economy documents |

## Author

Dmytro Marchuk ([@dmytro-mar](https://github.com/dmytro-mar)), team T6, Project Competition 2026.
