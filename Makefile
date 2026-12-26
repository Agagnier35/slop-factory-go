GO := ./scripts/go
.PHONY: run test check build fmt tools smoke
run:
	$(GO) run ./cmd/slop-factory
test:
	$(GO) test -race ./internal/sim ./internal/controls
check: test
	$(GO) vet ./...
	$(GO) build ./...
build:
	$(GO) build -o bin/slop-factory ./cmd/slop-factory
fmt:
	$(GO) fmt ./...
tools:
	GOBIN="$(CURDIR)/.tools/bin" $(GO) install golang.org/x/tools/gopls@v0.22.0
smoke:
	$(GO) run ./cmd/slop-factory -smoke-updates 120
