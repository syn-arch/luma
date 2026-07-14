package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

// Global structures to keep track of current path execution
var rootDir string

func main() {
	// Get current executable directory to keep luma portable
	exePath, err := os.Executable()
	if err != nil {
		fmt.Println("Error getting executable path:", err)
		os.Exit(1)
	}
	rootDir = filepath.Dir(exePath)
	// If binary is in build/, project root is one level up
	if filepath.Base(rootDir) == "build" {
		rootDir = filepath.Dir(rootDir)
	}

	var rootCmd = &cobra.Command{
		Use:   "luma",
		Short: "luma is a lightweight local development server manager",
		Long:  `A fast and modular CLI orchestrator for Apache, PHP, and MySQL on Windows.`,
	}

	// Register subcommands
	rootCmd.AddCommand(startCmd())
	rootCmd.AddCommand(stopCmd())
	rootCmd.AddCommand(restartCmd())
	rootCmd.AddCommand(statusCmd())
	rootCmd.AddCommand(phpCmd())
	rootCmd.AddCommand(mysqlCmd())
	rootCmd.AddCommand(autostartCmd())
	rootCmd.AddCommand(trayCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// Ensure the terminal is running with Admin Rights (Required for Symlinks)
func isCurrentProcessAdmin() bool {
	_, err := os.Open("\\\\.\\PHYSICALDRIVE0")
	return err == nil
}

// Helper to safely recreate symbolic links for version switching
func switchSymlink(targetSubFolder, linkName string) error {
	if !isCurrentProcessAdmin() {
		return fmt.Errorf("administrative privileges required to manage symlinks. Please restart terminal as Admin")
	}

	linkPath := filepath.Join(rootDir, "bin", targetSubFolder, "current")
	targetPath := filepath.Join(rootDir, "bin", targetSubFolder, linkName)

	// Verify target folder actually exists
	if _, err := os.Stat(targetPath); os.IsNotExist(err) {
		return fmt.Errorf("version folder '%s' does not exist in bin/%s", linkName, targetSubFolder)
	}

	// Remove old symlink/junction if it exists
	_ = os.Remove(linkPath)

	// Use Windows native cmd to create a directory symbolic link (/D)
	cmd := exec.Command("cmd", "/c", "mklink", "/D", linkPath, targetPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create symlink: %v", err)
	}

	return nil
}
