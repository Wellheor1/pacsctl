BINARY ?= pacsctl
GO ?= go

.PHONY: build test lint fmt vet clean

build:
	$(GO) build -o bin/$(BINARY) ./cmd/pacsctl

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

# golangci-lint is optional; vet always works with the Go toolchain
lint: vet
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run || \
		(echo "golangci-lint not installed; ran go vet only. Install: https://golangci-lint.run/welcome/install/" && exit 0)

fmt:
	$(GO) fmt ./...

clean:
	rm -rf bin/ coverage.out