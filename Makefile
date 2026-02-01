# HeosTUI Makefile

# Build variables
BINARY_NAME=heostui
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Installation directories
PREFIX?=/usr/local
BINDIR?=$(PREFIX)/bin
SYSTEMD_USER_DIR?=$(HOME)/.config/systemd/user

# Default HEOS configuration
HEOS_IP?=
HEOS_AUTO_DISCOVER?=true

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

.PHONY: all build clean test install uninstall install-user install-systemd uninstall-systemd help

all: build

## build: Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) .
	@echo "✓ Build complete: $(BINARY_NAME)"

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	@echo "✓ Clean complete"

## test: Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) verify
	@echo "✓ Dependencies ready"

## build-all: Build for all platforms
build-all:
	@echo "Building for all platforms..."
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME)-linux-amd64 .
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME)-windows-amd64.exe .
	@echo "✓ Multi-platform build complete"
	@ls -lh $(BINARY_NAME)-*

## install: Install to system directory (requires sudo)
install: build
	@echo "Installing to $(BINDIR)..."
	@if [ ! -w "$(BINDIR)" ]; then \
		echo "Note: Using sudo to install to $(BINDIR)"; \
		sudo install -m 755 $(BINARY_NAME) $(BINDIR)/; \
	else \
		install -m 755 $(BINARY_NAME) $(BINDIR)/; \
	fi
	@echo "✓ Installed to $(BINDIR)/$(BINARY_NAME)"

## install-user: Install to user directory (~/.local/bin)
install-user: build
	@echo "Installing to ~/.local/bin..."
	@mkdir -p $(HOME)/.local/bin
	install -m 755 $(BINARY_NAME) $(HOME)/.local/bin/
	@echo "✓ Installed to $(HOME)/.local/bin/$(BINARY_NAME)"
	@if ! echo $$PATH | grep -q "$(HOME)/.local/bin"; then \
		echo ""; \
		echo "⚠ Add to your PATH:"; \
		echo "  echo 'export PATH=\"\$$HOME/.local/bin:\$$PATH\"' >> ~/.bashrc"; \
		echo "  echo 'export PATH=\"\$$HOME/.local/bin:\$$PATH\"' >> ~/.zshrc"; \
	fi

## uninstall: Remove from system directory (requires sudo)
uninstall:
	@echo "Uninstalling from $(BINDIR)..."
	@if [ ! -w "$(BINDIR)" ]; then \
		sudo rm -f $(BINDIR)/$(BINARY_NAME); \
	else \
		rm -f $(BINDIR)/$(BINARY_NAME); \
	fi
	@echo "✓ Uninstalled from $(BINDIR)"

## uninstall-user: Remove from user directory
uninstall-user:
	@echo "Uninstalling from ~/.local/bin..."
	rm -f $(HOME)/.local/bin/$(BINARY_NAME)
	@echo "✓ Uninstalled from ~/.local/bin"

## install-systemd: Install and enable systemd user service
install-systemd: install-user
	@echo "Installing systemd service..."
	@mkdir -p $(SYSTEMD_USER_DIR)
	@if [ -n "$(HEOS_IP)" ]; then \
		EXEC_START="$(HOME)/.local/bin/$(BINARY_NAME) --daemon -ip $(HEOS_IP)"; \
	else \
		EXEC_START="$(HOME)/.local/bin/$(BINARY_NAME) --daemon --discover"; \
	fi; \
	echo "[Unit]" > $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "Description=HeosTUI MPRIS Daemon" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "Documentation=https://github.com/stashluk/heostui" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "After=network.target sound.target" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "[Service]" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "Type=simple" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "ExecStart=$$EXEC_START" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "Restart=on-failure" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "RestartSec=5" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "[Install]" >> $(SYSTEMD_USER_DIR)/heostui.service; \
	echo "WantedBy=default.target" >> $(SYSTEMD_USER_DIR)/heostui.service
	systemctl --user daemon-reload
	systemctl --user enable heostui.service
	systemctl --user start heostui.service
	@echo "✓ Systemd service installed and started"
	@echo ""
	@echo "Service management:"
	@echo "  Status: systemctl --user status heostui"
	@echo "  Logs:   journalctl --user -u heostui -f"
	@echo "  Stop:   systemctl --user stop heostui"

## uninstall-systemd: Disable and remove systemd service
uninstall-systemd:
	@echo "Removing systemd service..."
	-systemctl --user stop heostui.service 2>/dev/null
	-systemctl --user disable heostui.service 2>/dev/null
	rm -f $(SYSTEMD_USER_DIR)/heostui.service
	systemctl --user daemon-reload
	@echo "✓ Systemd service removed"

## run: Build and run with auto-discovery
run: build
	./$(BINARY_NAME) --discover

## run-daemon: Build and run in daemon mode
run-daemon: build
	./$(BINARY_NAME) --daemon --discover --notifications

## help: Show this help message
help:
	@echo "HeosTUI Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make <target>"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'
	@echo ""
	@echo "Variables:"
	@echo "  PREFIX       Installation prefix (default: /usr/local)"
	@echo "  BINDIR       Binary directory (default: /usr/local/bin)"
	@echo "  HEOS_IP      HEOS device IP for systemd service"
	@echo ""
	@echo "Examples:"
	@echo "  make build"
	@echo "  make install-user"
	@echo "  make install-systemd HEOS_IP=192.168.1.100"
	@echo "  make uninstall-user uninstall-systemd"
