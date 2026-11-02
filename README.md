# ASM Simulator

A browser game about building a computer and programming it in LC-3 assembly. The emulator is written in Go and compiled to WebAssembly.

## Requirements

- Go 1.22+
- GNU Make and a POSIX shell (on Windows, Git Bash provides both)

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
- `make clean` removes the build output.
