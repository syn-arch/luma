package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func phpCmd() *cobra.Command {
	var phpCmd = &cobra.Command{
		Use:   "php",
		Short: "Manage PHP versions",
	}

	// php list
	var listCmd = &cobra.Command{
		Use:   "list",
		Short: "List all available PHP versions",
		Run: func(cmd *cobra.Command, args []string) {
			phpDir := filepath.Join(rootDir, "bin", "php")
			files, err := os.ReadDir(phpDir)
			if err != nil {
				fmt.Println("❌ Could not read PHP directory:", err)
				return
			}

			fmt.Println("Available PHP Versions:")
			for _, file := range files {
				if file.IsDir() && file.Name() != "current" {
					fmt.Printf("  - %s\n", file.Name())
				}
			}
		},
	}

	// php switch <version>
	var switchCmd = &cobra.Command{
		Use:   "switch [version-folder-name]",
		Short: "Switch active PHP version",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			targetVersion := args[0] // e.g., "php-8.3"
			fmt.Printf("🔄 Switching PHP to %s...\n", targetVersion)

			// Execute the symlink swap
			err := switchSymlink("php", targetVersion)
			if err != nil {
				fmt.Printf("❌ Error: %v\n", err)
				return
			}

			fmt.Printf("✅ PHP successfully switched to %s!\n", targetVersion)
			fmt.Println("ℹ️  Run 'luma stop' and 'luma start' to reload Apache configurations.")
		},
	}

	phpCmd.AddCommand(listCmd)
	phpCmd.AddCommand(switchCmd)
	return phpCmd
}
