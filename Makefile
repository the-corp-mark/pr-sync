.PHONY: build build-all clean test help version

help:
	@echo "pr-sync build targets:"
	@echo ""
	@echo "  make build       - Build binary to ./bin/pr-sync"
	@echo "  make install     - Install binary to \$$GOBIN (usually \$$HOME/go/bin)"
	@echo "  make build-all   - Build for all platforms (macOS, Linux, Windows)"
	@echo "  make clean       - Remove build artifacts"
	@echo "  make test        - Run tests"
	@echo "  make version     - Show version info"
	@echo ""

VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo "dev")
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS = -ldflags "-X main.Version=$(VERSION) -X main.Commit=$(COMMIT)"

build:
	go build $(LDFLAGS) -o bin/pr-sync

install:
	go install $(LDFLAGS)

build-all: clean
	@echo "Building for all platforms..."
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o dist/pr-sync-darwin-amd64
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o dist/pr-sync-darwin-arm64
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o dist/pr-sync-linux-amd64
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o dist/pr-sync-linux-arm64
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/pr-sync-windows-amd64.exe
	GOOS=windows GOARCH=arm64 go build $(LDFLAGS) -o dist/pr-sync-windows-arm64.exe
	@echo "✓ Build complete. Binaries in ./dist/"

clean:
	rm -rf bin/ dist/

test:
	go test ./... -v

version:
	@if [ -f ./bin/pr-sync ]; then ./bin/pr-sync --version; elif which pr-sync > /dev/null; then pr-sync --version; else echo "Build first with: make build or make install"; fi

release:
	@echo "For full releases with GitHub:"
	@echo "  1. git remote add origin <repo-url>"
	@echo "  2. git tag v1.2.3"
	@echo "  3. git push origin v1.2.3"
	@echo "  4. export GITHUB_TOKEN=ghp_..."
	@echo "  5. goreleaser release --clean"
	@echo ""
	@echo "For local snapshot builds:"
	@echo "  make build-all"
