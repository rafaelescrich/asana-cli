# asana-cli Makefile
# Install to system: make install (may need sudo)
# Install to user dir: PREFIX=$(HOME)/.local make install

PREFIX ?= /usr/local
BINARY = asana
INSTALL_PATH = $(PREFIX)/bin/$(BINARY)

# Linter/security tool versions (go run ...@version)
# Use latest for gosec (pin to v2.23.0 if you need reproducible builds)
GOSEC_VERSION = latest
GOLINT_VERSION = v0.0.0-20210508222113-6edffad5e616

.PHONY: build install uninstall fmt fmt-check gosec lint check

build:
	go build -buildvcs=false -o $(BINARY) .

install: build
	install -d $(PREFIX)/bin
	install -m 755 $(BINARY) $(INSTALL_PATH)
	@echo "Installed $(BINARY) to $(INSTALL_PATH)"
	@echo "Ensure $(PREFIX)/bin is in your PATH."

uninstall:
	rm -f $(INSTALL_PATH)
	@echo "Removed $(INSTALL_PATH)"

# Formatting: check only (fail if not formatted)
fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Code not formatted. Run 'make fmt' to fix."; gofmt -l .; exit 1)

# Formatting: fix
fmt:
	gofmt -s -w .

# Security: run gosec
gosec:
	go run github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION) -quiet ./...

# Lint: run golint
lint:
	go run golang.org/x/lint/golint@$(GOLINT_VERSION) ./...

# Run all checks (format, security, lint, tests)
check: fmt-check gosec lint
	go test ./...
