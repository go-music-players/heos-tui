package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const version = "1.0.0"

type InstallConfig struct {
	InstallDir       string
	HeosIP           string
	AutoDiscover     bool
	Notifications    bool
	InstallSystemd   bool
	NonInteractive   bool
}

func main() {
	config := &InstallConfig{}

	flag.StringVar(&config.InstallDir, "dir", "", "Installation directory")
	flag.StringVar(&config.HeosIP, "ip", "", "HEOS device IP address")
	flag.BoolVar(&config.AutoDiscover, "discover", false, "Use auto-discovery")
	flag.BoolVar(&config.Notifications, "notifications", false, "Enable notifications (Linux only)")
	flag.BoolVar(&config.InstallSystemd, "systemd", false, "Install systemd service (Linux only)")
	flag.BoolVar(&config.NonInteractive, "y", false, "Non-interactive mode (use defaults)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "HeosTUI Installer v%s\n\n", version)
		fmt.Fprintf(os.Stderr, "Usage: go run cmd/installer/main.go [OPTIONS]\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  go run cmd/installer/main.go                          # Interactive mode\n")
		fmt.Fprintf(os.Stderr, "  go run cmd/installer/main.go --dir ~/.local/bin -y   # Quick install\n")
		fmt.Fprintf(os.Stderr, "  go run cmd/installer/main.go --systemd --ip 192.168.1.100\n")
	}

	flag.Parse()

	printBanner()

	if err := runInstaller(config); err != nil {
		printError(fmt.Sprintf("Installation failed: %v", err))
		os.Exit(1)
	}

	printSuccess("\n✓ Installation complete!")
}

func printBanner() {
	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════╗")
	fmt.Println("║   HeosTUI Installer                   ║")
	fmt.Println("║   Cross-Platform Installation Tool    ║")
	fmt.Println("╚═══════════════════════════════════════╝")
	fmt.Println()
}

func runInstaller(config *InstallConfig) error {
	// Check Go installation
	if !checkGo() {
		return fmt.Errorf("Go is not installed. Visit https://go.dev/doc/install")
	}

	// Build binary
	printInfo("Building heostui...")
	if err := buildBinary(); err != nil {
		return fmt.Errorf("build failed: %w", err)
	}
	printSuccess("✓ Build successful")

	// Determine installation directory
	if config.InstallDir == "" {
		config.InstallDir = getDefaultInstallDir(config.NonInteractive)
	}

	// Install binary
	printInfo(fmt.Sprintf("Installing to %s...", config.InstallDir))
	if err := installBinary(config.InstallDir); err != nil {
		return fmt.Errorf("installation failed: %w", err)
	}
	printSuccess(fmt.Sprintf("✓ Installed to %s/heostui", config.InstallDir))

	// Check PATH
	checkPath(config.InstallDir)

	// Configure HEOS (interactive mode only)
	if !config.NonInteractive {
		configureHEOS(config)
	}

	// Install systemd service (Linux only)
	if runtime.GOOS == "linux" && (config.InstallSystemd || (!config.NonInteractive && askYesNo("\nInstall systemd service for auto-start?"))) {
		if err := installSystemdService(config); err != nil {
			printWarning(fmt.Sprintf("Systemd installation failed: %v", err))
		} else {
			printSuccess("✓ Systemd service installed")
		}
	}

	// Print usage
	printUsage(config)

	return nil
}

func checkGo() bool {
	cmd := exec.Command("go", "version")
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

func buildBinary() error {
	binaryName := "heostui"
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}

	cmd := exec.Command("go", "build", "-o", binaryName, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func getDefaultInstallDir(nonInteractive bool) string {
	switch runtime.GOOS {
	case "windows":
		// Windows: user's local AppData
		if appData := os.Getenv("LOCALAPPDATA"); appData != "" {
			return filepath.Join(appData, "Programs", "heostui")
		}
		return filepath.Join(os.Getenv("USERPROFILE"), "heostui")

	case "darwin", "linux":
		homeDir, _ := os.UserHomeDir()
		defaultDir := filepath.Join(homeDir, ".local", "bin")

		if nonInteractive {
			return defaultDir
		}

		fmt.Println("\nChoose installation location:")
		fmt.Println("  1) ~/.local/bin (recommended)")
		fmt.Println("  2) /usr/local/bin (system-wide, requires permissions)")
		fmt.Println("  3) ~/bin")
		fmt.Print("\nSelect option [1-3] (default: 1): ")

		reader := bufio.NewReader(os.Stdin)
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "2":
			return "/usr/local/bin"
		case "3":
			return filepath.Join(homeDir, "bin")
		default:
			return defaultDir
		}

	default:
		return "."
	}
}

func installBinary(installDir string) error {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(installDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Source and destination paths
	srcName := "heostui"
	if runtime.GOOS == "windows" {
		srcName += ".exe"
	}

	src := srcName
	dst := filepath.Join(installDir, srcName)

	// Copy file
	if err := copyFile(src, dst); err != nil {
		return err
	}

	// Make executable (Unix-like systems)
	if runtime.GOOS != "windows" {
		if err := os.Chmod(dst, 0755); err != nil {
			return fmt.Errorf("failed to make executable: %w", err)
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return err
	}

	return destFile.Sync()
}

func checkPath(installDir string) {
	pathEnv := os.Getenv("PATH")
	if !strings.Contains(pathEnv, installDir) {
		printWarning(fmt.Sprintf("\n%s is not in your PATH", installDir))
		printInfo("\nAdd to your shell profile:")

		switch runtime.GOOS {
		case "windows":
			fmt.Printf("  Set PATH environment variable to include: %s\n", installDir)
			fmt.Println("  Or use: setx PATH \"%PATH%;" + installDir + "\"")
		default:
			fmt.Printf("  echo 'export PATH=\"%s:$PATH\"' >> ~/.bashrc\n", installDir)
			fmt.Printf("  echo 'export PATH=\"%s:$PATH\"' >> ~/.zshrc\n", installDir)
		}
	} else {
		printSuccess(fmt.Sprintf("✓ %s is in your PATH", installDir))
	}
}

func configureHEOS(config *InstallConfig) {
	if config.AutoDiscover || config.HeosIP != "" {
		return
	}

	fmt.Println()
	if askYesNo("Use auto-discovery for HEOS device?") {
		config.AutoDiscover = true
	} else {
		fmt.Print("Enter HEOS device IP address: ")
		reader := bufio.NewReader(os.Stdin)
		ip, _ := reader.ReadString('\n')
		config.HeosIP = strings.TrimSpace(ip)
		if config.HeosIP == "" {
			printWarning("No IP provided, will use auto-discovery")
			config.AutoDiscover = true
		}
	}

	if runtime.GOOS == "linux" && askYesNo("Enable desktop notifications?") {
		config.Notifications = true
	}
}

func installSystemdService(config *InstallConfig) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	serviceDir := filepath.Join(homeDir, ".config", "systemd", "user")
	if err := os.MkdirAll(serviceDir, 0755); err != nil {
		return err
	}

	// Build ExecStart command
	binPath := filepath.Join(config.InstallDir, "heostui")
	execCmd := binPath + " --daemon"

	if config.AutoDiscover {
		execCmd += " --discover"
	} else if config.HeosIP != "" {
		execCmd += " -ip " + config.HeosIP
	} else {
		execCmd += " --discover"
	}

	if config.Notifications {
		execCmd += " --notifications"
	}

	// Create service file
	serviceContent := fmt.Sprintf(`[Unit]
Description=HeosTUI MPRIS Daemon
Documentation=https://github.com/stashluk/heostui
After=network.target sound.target

[Service]
Type=simple
ExecStart=%s
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
`, execCmd)

	serviceFile := filepath.Join(serviceDir, "heostui.service")
	if err := os.WriteFile(serviceFile, []byte(serviceContent), 0644); err != nil {
		return err
	}

	// Reload systemd
	exec.Command("systemctl", "--user", "daemon-reload").Run()

	// Ask to enable/start
	if askYesNo("Enable and start service now?") {
		exec.Command("systemctl", "--user", "enable", "heostui.service").Run()
		exec.Command("systemctl", "--user", "start", "heostui.service").Run()

		printInfo("\nService management:")
		printInfo("  Status: systemctl --user status heostui")
		printInfo("  Logs:   journalctl --user -u heostui -f")
		printInfo("  Stop:   systemctl --user stop heostui")
	}

	return nil
}

func printUsage(config *InstallConfig) {
	binaryName := "heostui"
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}

	cmd := filepath.Join(config.InstallDir, binaryName)

	// Use just the command name if it's in PATH
	pathEnv := os.Getenv("PATH")
	if strings.Contains(pathEnv, config.InstallDir) {
		cmd = binaryName
	}

	fmt.Println("\nUsage examples:")
	fmt.Printf("  %s --discover\n", cmd)

	if config.HeosIP != "" {
		fmt.Printf("  %s -ip %s\n", cmd, config.HeosIP)
		if config.Notifications {
			fmt.Printf("  %s -ip %s --notifications\n", cmd, config.HeosIP)
		}
	} else {
		fmt.Printf("  %s -ip <ip-address>\n", cmd)
	}

	fmt.Println("\nDocumentation:")
	fmt.Println("  https://github.com/stashluk/heostui")
}

func askYesNo(question string) bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s [y/N]: ", question)
	response, _ := reader.ReadString('\n')
	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}

func printInfo(msg string) {
	fmt.Printf("ℹ %s\n", msg)
}

func printSuccess(msg string) {
	fmt.Printf("✓ %s\n", msg)
}

func printWarning(msg string) {
	fmt.Printf("⚠ %s\n", msg)
}

func printError(msg string) {
	fmt.Fprintf(os.Stderr, "✗ %s\n", msg)
}
