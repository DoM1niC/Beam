package launcher

import (
	"beam/client/library"
	"beam/shared"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

type Launcher struct {
	library *library.Library
}

func New(lib *library.Library) *Launcher {
	return &Launcher{library: lib}
}

// Launch starts an installed application
func (l *Launcher) Launch(appID string) error {
	return l.LaunchWithParams(appID, "")
}

// LaunchWithParams starts an installed application with custom parameters
func (l *Launcher) LaunchWithParams(appID, params string) error {
	// Load manifest
	manifest, err := l.library.LoadManifest(appID)
	if err != nil {
		return fmt.Errorf("app not installed: %w", err)
	}

	// Get absolute paths
	installPath, err := filepath.Abs(manifest.InstallPath)
	if err != nil {
		return fmt.Errorf("invalid install path: %w", err)
	}

	execPath := filepath.Join(installPath, manifest.Executable)

	// Check if executable exists
	if !shared.FileExists(execPath) {
		return fmt.Errorf("executable not found: %s", execPath)
	}

	// Get working directory (app install path)
	workDir := installPath

	// Create command with absolute path and optional parameters
	var cmd *exec.Cmd
	if params != "" {
		// Parse parameters and add them
		if runtime.GOOS == "windows" {
			cmd = exec.Command(execPath)
		} else {
			os.Chmod(execPath, 0755)
			cmd = exec.Command(execPath)
		}
		// Add parameters as separate arguments
		cmd.Args = append(cmd.Args, parseParams(params)...)
	} else {
		if runtime.GOOS == "windows" {
			cmd = exec.Command(execPath)
		} else {
			os.Chmod(execPath, 0755)
			cmd = exec.Command(execPath)
		}
	}

	cmd.Dir = workDir

	// Start process in background (detached)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to launch: %w", err)
	}

	// Don't wait for process to finish (runs in background)
	go cmd.Wait()

	return nil
}

// parseParams splits parameter string into individual arguments
func parseParams(params string) []string {
	// Simple split by spaces (could be improved to handle quoted strings)
	var args []string
	current := ""
	inQuotes := false

	for _, char := range params {
		if char == '"' {
			inQuotes = !inQuotes
		} else if char == ' ' && !inQuotes {
			if current != "" {
				args = append(args, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}

	if current != "" {
		args = append(args, current)
	}

	return args
}

// CreateShortcut creates a desktop shortcut for an app
func (l *Launcher) CreateShortcut(appID string) error {
	manifest, err := l.library.LoadManifest(appID)
	if err != nil {
		return err
	}

	execPath := filepath.Join(manifest.InstallPath, manifest.Executable)

	switch runtime.GOOS {
	case "windows":
		return l.createWindowsShortcut(manifest.Name, execPath)
	case "linux":
		return l.createLinuxDesktopEntry(manifest.Name, execPath, appID)
	default:
		return fmt.Errorf("shortcuts not supported on %s", runtime.GOOS)
	}
}

// createWindowsShortcut creates a .lnk file on Windows
func (l *Launcher) createWindowsShortcut(name, target string) error {
	// Get desktop path
	desktop := filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	shortcutPath := filepath.Join(desktop, name+".lnk")

	// Create PowerShell script to create shortcut
	psScript := fmt.Sprintf(`
		$WshShell = New-Object -comObject WScript.Shell
		$Shortcut = $WshShell.CreateShortcut("%s")
		$Shortcut.TargetPath = "%s"
		$Shortcut.WorkingDirectory = "%s"
		$Shortcut.Save()
	`, shortcutPath, target, filepath.Dir(target))

	cmd := exec.Command("powershell", "-Command", psScript)
	return cmd.Run()
}

// createLinuxDesktopEntry creates a .desktop file on Linux
func (l *Launcher) createLinuxDesktopEntry(name, execPath, appID string) error {
	// Get desktop path
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	desktopPath := filepath.Join(homeDir, "Desktop", name+".desktop")

	// Get icon path if exists
	iconPath := l.library.GetCachedImage(appID, "cover.jpg")

	// Create desktop entry content
	content := fmt.Sprintf(`[Desktop Entry]
Version=1.0
Type=Application
Name=%s
Exec=%s
Icon=%s
Terminal=false
Categories=Game;
`, name, execPath, iconPath)

	// Write desktop entry
	if err := os.WriteFile(desktopPath, []byte(content), 0755); err != nil {
		return err
	}

	return nil
}

// GetRunningProcesses returns list of running Beam apps (placeholder)
func (l *Launcher) GetRunningProcesses() ([]string, error) {
	// This would track running processes launched through Beam
	// For now, return empty list
	return []string{}, nil
}
