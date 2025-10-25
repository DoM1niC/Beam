package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

var lockFile *os.File

// CheckSingleInstance ensures only one instance of the client is running
func CheckSingleInstance() error {
	// Get lock file path
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	lockPath := filepath.Join(homeDir, ".beam", "beam.lock")

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(lockPath), 0755); err != nil {
		return fmt.Errorf("failed to create lock directory: %w", err)
	}

	// Check if lock file exists
	if _, err := os.Stat(lockPath); err == nil {
		// Lock file exists - check if process is still running
		data, err := os.ReadFile(lockPath)
		if err == nil {
			pidStr := strings.TrimSpace(string(data))
			pid, err := strconv.Atoi(pidStr)
			if err == nil && isProcessRunning(pid) {
				return fmt.Errorf("another instance of Beam is already running (PID: %d)", pid)
			}
		}
		// Process not running or couldn't read PID - remove stale lock file
		os.Remove(lockPath)
	}

	// Try to create the lock file exclusively
	lockFile, err = os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("failed to create lock file: %w", err)
	}

	// Write our PID to the lock file
	pid := os.Getpid()
	lockFile.WriteString(fmt.Sprintf("%d", pid))
	lockFile.Sync()

	return nil
}

// isProcessRunning checks if a process with the given PID is running
func isProcessRunning(pid int) bool {
	// On Windows, use tasklist to check if process exists
	cmd := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/NH")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	// If the PID is found, output will contain it
	return strings.Contains(string(output), strconv.Itoa(pid))
}

// ReleaseLock releases the instance lock
func ReleaseLock() {
	if lockFile != nil {
		lockFile.Close()

		// Remove lock file
		homeDir, _ := os.UserHomeDir()
		lockPath := filepath.Join(homeDir, ".beam", "beam.lock")
		os.Remove(lockPath)
	}
}
