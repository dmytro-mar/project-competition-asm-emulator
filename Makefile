WEB := web
WASM := $(WEB)/main.wasm
WASM_EXEC := $(WEB)/wasm_exec.js

.PHONY: build serve test clean

build: $(WASM_EXEC)
	GOOS=js GOARCH=wasm go build -o $(WASM) ./cmd/wasm

# wasm_exec.js must match the Go version that built the .wasm; Go 1.24 moved it from misc/wasm to lib/wasm.
$(WASM_EXEC):
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $@ 2>/dev/null || cp "$$(go env GOROOT)/misc/wasm/wasm_exec.js" $@

serve: build
	go run ./cmd/serve -dir $(WEB)

test:
	go test ./...

clean:
	rm -f $(WASM) $(WASM_EXEC)
