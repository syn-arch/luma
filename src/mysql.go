package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func mysqlCmd() *cobra.Command {
	var mysqlCmd = &cobra.Command{
		Use:   "mysql",
		Short: "Manage MySQL versions",
	}

	// luma mysql list
	var listCmd = &cobra.Command{
		Use:   "list",
		Short: "List all available MySQL versions",
		Run: func(cmd *cobra.Command, args []string) {
			mysqlDir := filepath.Join(rootDir, "bin", "mysql")
			files, err := os.ReadDir(mysqlDir)
			if err != nil {
				fmt.Println("❌ Could not read MySQL directory:", err)
				return
			}

			fmt.Println("Available MySQL Versions:")
			for _, file := range files {
				// Pastikan hanya membaca folder dan mengabaikan symlink 'current'
				if file.IsDir() && file.Name() != "current" {
					fmt.Printf("  - %s\n", file.Name())
				}
			}
		},
	}

	// luma mysql switch <version-folder>
	var switchCmd = &cobra.Command{
		Use:   "switch [version-folder-name]",
		Short: "Switch active MySQL version",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			targetVersion := args[0] // Contoh: "mysql-8.4"
			fmt.Printf("🔄 Switching MySQL to %s...\n", targetVersion)

			// Panggil fungsi symlink swap dengan target folder "mysql"
			err := switchSymlink("mysql", targetVersion)
			if err != nil {
				fmt.Printf("❌ Error: %v\n", err)
				return
			}

			fmt.Printf("✅ MySQL successfully switched to %s!\n", targetVersion)
			fmt.Println("ℹ️  If services are running, execute 'luma stop' and 'luma start' to apply changes.")
		},
	}

	mysqlCmd.AddCommand(listCmd)
	mysqlCmd.AddCommand(switchCmd)
	return mysqlCmd
}
