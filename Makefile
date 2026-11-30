WEB := web
WASM := $(WEB)/main.wasm
WASM_EXEC := $(WEB)/wasm_exec.js
GOLANGCI_LINT_VERSION := 2.15.0
GOLANGCI_LINT := bin/golangci-lint-$(GOLANGCI_LINT_VERSION)$(shell go env GOEXE)

.PHONY: build serve test test-web lint hooks clean

build: $(WASM_EXEC)
	GOOS=js GOARCH=wasm go build -o $(WASM) ./cmd/wasm

# wasm_exec.js must match the Go version that built the .wasm; Go 1.24 moved it from misc/wasm to lib/wasm.
$(WASM_EXEC):
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $@ 2>/dev/null || cp "$$(go env GOROOT)/misc/wasm/wasm_exec.js" $@

serve: build
	go run ./cmd/serve -dir $(WEB)

test:
	go test ./...

# Runs the page-side tests in Node against the built main.wasm.
test-web: build
	node --test --test-force-exit "test/web/*.test.mjs"

# cmd/wasm only compiles for js/wasm, so a second pass is needed to lint it.
lint: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run ./...
	GOOS=js GOARCH=wasm $(GOLANGCI_LINT) run ./...

$(GOLANGCI_LINT):
	sh scripts/install-golangci-lint.sh $(GOLANGCI_LINT_VERSION) $@

hooks:
	git config core.hooksPath .githooks

clean:
	rm -f $(WASM) $(WASM_EXEC)
