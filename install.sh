#!/bin/bash
# HeosTUI Installation Script

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Default values
INSTALL_DIR=""
INSTALL_SYSTEMD=false
HEOS_IP=""
ENABLE_NOTIFICATIONS=false
AUTO_DISCOVER=false

# Print colored message
print_info() {
    echo -e "${BLUE}ℹ ${NC}$1"
}

print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}⚠${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
}

# Check if running on Linux
check_platform() {
    if [[ "$(uname)" != "Linux" ]]; then
        print_warning "This script is optimized for Linux"
        print_info "For macOS/Windows, copy the binary manually"
    fi
}

# Check dependencies
check_dependencies() {
    print_info "Checking dependencies..."

    if ! command -v go &> /dev/null; then
        print_error "Go is not installed (required for building)"
        print_info "Visit https://go.dev/doc/install"
        exit 1
    fi

    print_success "Go $(go version | awk '{print $3}') found"
}

# Build the binary
build_binary() {
    print_info "Building heostui..."

    if ! go build -o heostui .; then
        print_error "Build failed"
        exit 1
    fi

    print_success "Build successful ($(du -h heostui | awk '{print $1}'))"
}

# Determine installation directory
determine_install_dir() {
    if [[ -n "$INSTALL_DIR" ]]; then
        return
    fi

    echo ""
    print_info "Choose installation location:"
    echo "  1) /usr/local/bin (system-wide, requires sudo)"
    echo "  2) ~/.local/bin (user-only, recommended)"
    echo "  3) ~/bin (user-only, alternative)"
    echo "  4) Custom path"
    echo ""
    read -p "Select option [1-4] (default: 2): " choice

    case "$choice" in
        1)
            INSTALL_DIR="/usr/local/bin"
            ;;
        3)
            INSTALL_DIR="$HOME/bin"
            ;;
        4)
            read -p "Enter custom path: " INSTALL_DIR
            ;;
        2|"")
            INSTALL_DIR="$HOME/.local/bin"
            ;;
        *)
            print_error "Invalid choice"
            exit 1
            ;;
    esac
}

# Install binary
install_binary() {
    print_info "Installing to $INSTALL_DIR..."

    # Create directory if it doesn't exist
    if [[ ! -d "$INSTALL_DIR" ]]; then
        mkdir -p "$INSTALL_DIR" || {
            print_error "Failed to create $INSTALL_DIR"
            exit 1
        }
    fi

    # Check if we need sudo
    if [[ ! -w "$INSTALL_DIR" ]]; then
        print_warning "Using sudo to install to $INSTALL_DIR"
        sudo cp heostui "$INSTALL_DIR/" || {
            print_error "Installation failed"
            exit 1
        }
    else
        cp heostui "$INSTALL_DIR/" || {
            print_error "Installation failed"
            exit 1
        }
    fi

    # Make executable
    chmod +x "$INSTALL_DIR/heostui" 2>/dev/null || sudo chmod +x "$INSTALL_DIR/heostui"

    print_success "Installed to $INSTALL_DIR/heostui"
}

# Check if directory is in PATH
check_path() {
    if ! echo "$PATH" | grep -q "$INSTALL_DIR"; then
        print_warning "$INSTALL_DIR is not in your PATH"
        print_info "Add to your shell profile:"

        if [[ -f "$HOME/.bashrc" ]]; then
            echo "    echo 'export PATH=\"$INSTALL_DIR:\$PATH\"' >> ~/.bashrc"
        fi

        if [[ -f "$HOME/.zshrc" ]]; then
            echo "    echo 'export PATH=\"$INSTALL_DIR:\$PATH\"' >> ~/.zshrc"
        fi

        echo ""
        print_info "Or run: export PATH=\"$INSTALL_DIR:\$PATH\""
        echo ""
    else
        print_success "$INSTALL_DIR is in your PATH"
    fi
}

# Configure HEOS connection
configure_heos() {
    echo ""
    print_info "HEOS Device Configuration"
    echo ""
    read -p "Use auto-discovery? [Y/n]: " use_auto

    if [[ "$use_auto" =~ ^[Nn]$ ]]; then
        read -p "Enter HEOS device IP address: " HEOS_IP
        if [[ -z "$HEOS_IP" ]]; then
            print_warning "No IP provided, will use auto-discovery"
            AUTO_DISCOVER=true
        fi
    else
        AUTO_DISCOVER=true
    fi
}

# Ask about notifications
configure_notifications() {
    if [[ "$(uname)" == "Linux" ]]; then
        echo ""
        read -p "Enable desktop notifications? [y/N]: " enable_notif
        if [[ "$enable_notif" =~ ^[Yy]$ ]]; then
            ENABLE_NOTIFICATIONS=true
        fi
    fi
}

# Install systemd service
install_systemd_service() {
    if [[ "$(uname)" != "Linux" ]]; then
        return
    fi

    echo ""
    read -p "Install systemd service for auto-start? [y/N]: " install_service

    if [[ ! "$install_service" =~ ^[Yy]$ ]]; then
        return
    fi

    local service_dir="$HOME/.config/systemd/user"
    mkdir -p "$service_dir"

    # Build ExecStart command
    local exec_cmd="$INSTALL_DIR/heostui --daemon"

    if [[ "$AUTO_DISCOVER" == true ]]; then
        exec_cmd="$exec_cmd --discover"
    elif [[ -n "$HEOS_IP" ]]; then
        exec_cmd="$exec_cmd -ip $HEOS_IP"
    else
        exec_cmd="$exec_cmd --discover"
    fi

    if [[ "$ENABLE_NOTIFICATIONS" == true ]]; then
        exec_cmd="$exec_cmd --notifications"
    fi

    # Create service file
    cat > "$service_dir/heostui.service" <<EOF
[Unit]
Description=HeosTUI MPRIS Daemon
Documentation=https://github.com/stashluk/heostui
After=network.target sound.target

[Service]
Type=simple
ExecStart=$exec_cmd
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
EOF

    print_success "Systemd service created at $service_dir/heostui.service"

    # Enable and start
    echo ""
    read -p "Enable and start service now? [y/N]: " start_now

    if [[ "$start_now" =~ ^[Yy]$ ]]; then
        systemctl --user daemon-reload
        systemctl --user enable heostui.service
        systemctl --user start heostui.service

        print_success "Service enabled and started"
        print_info "Check status: systemctl --user status heostui"
        print_info "View logs: journalctl --user -u heostui -f"
    else
        print_info "To enable later: systemctl --user enable --now heostui"
    fi
}

# Print usage information
print_usage() {
    local cmd="heostui"

    if [[ "$INSTALL_DIR" != "/usr/local/bin" ]] && ! echo "$PATH" | grep -q "$INSTALL_DIR"; then
        cmd="$INSTALL_DIR/heostui"
    fi

    echo ""
    print_success "Installation complete!"
    echo ""
    echo "Usage examples:"
    echo "  $cmd --discover                    # Auto-discover HEOS devices"

    if [[ -n "$HEOS_IP" ]]; then
        echo "  $cmd -ip $HEOS_IP              # Connect to your HEOS device"
    else
        echo "  $cmd -ip <ip>                      # Connect to specific IP"
    fi

    if [[ "$ENABLE_NOTIFICATIONS" == true ]]; then
        echo "  $cmd -ip $HEOS_IP --notifications  # With track notifications"
    fi

    echo ""
    echo "Documentation:"
    echo "  https://github.com/stashluk/heostui"
    echo ""
}

# Main installation flow
main() {
    echo ""
    echo "╔═══════════════════════════════════════╗"
    echo "║   HeosTUI Installation Script         ║"
    echo "╚═══════════════════════════════════════╝"
    echo ""

    check_platform
    check_dependencies
    build_binary
    determine_install_dir
    install_binary
    check_path
    configure_heos
    configure_notifications
    install_systemd_service
    print_usage
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --dir)
            INSTALL_DIR="$2"
            shift 2
            ;;
        --systemd)
            INSTALL_SYSTEMD=true
            shift
            ;;
        --ip)
            HEOS_IP="$2"
            shift 2
            ;;
        --notifications)
            ENABLE_NOTIFICATIONS=true
            shift
            ;;
        --discover)
            AUTO_DISCOVER=true
            shift
            ;;
        -h|--help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --dir DIR              Installation directory"
            echo "  --systemd              Install systemd service"
            echo "  --ip IP                HEOS device IP address"
            echo "  --discover             Use auto-discovery"
            echo "  --notifications        Enable desktop notifications"
            echo "  -h, --help             Show this help"
            echo ""
            echo "Interactive mode (no options): Prompts for all settings"
            exit 0
            ;;
        *)
            print_error "Unknown option: $1"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# Run installation
main
