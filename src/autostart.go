package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"golang.org/x/sys/windows/registry"
)

func autostartCmd() *cobra.Command {
	var autostartCmd = &cobra.Command{
		Use:   "autostart",
		Short: "Manage Windows startup",
	}

	const regKey = `Software\Microsoft\Windows\CurrentVersion\Run`
	const regName = "Luma"

	var enableCmd = &cobra.Command{
		Use:   "enable",
		Short: "Enable autostart on Windows logon",
		Run: func(cmd *cobra.Command, args []string) {
			exePath, err := os.Executable()
			if err != nil {
				fmt.Println("❌ Error getting executable path:", err)
				return
			}
			root := filepath.Dir(exePath)
			if filepath.Base(root) == "build" {
				root = filepath.Dir(root)
			}
			vbsPath := filepath.Join(root, "start-luma.vbs")

			// VBS launches luma tray hidden (windowStyle=0). Tray icon in notification area.
			// No console window. User controls via tray menu.
			k, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.SET_VALUE)
			if err != nil {
				fmt.Println("❌ Failed to open registry Run key:", err)
				return
			}
			defer k.Close()

			if err := k.SetStringValue(regName, `"`+vbsPath+`"`); err != nil {
				fmt.Println("❌ Failed to set registry value:", err)
				return
			}

			fmt.Println("✅ Autostart enabled — tray launches silently at login.")
		},
	}

	var disableCmd = &cobra.Command{
		Use:   "disable",
		Short: "Disable autostart on Windows logon",
		Run: func(cmd *cobra.Command, args []string) {
			k, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.SET_VALUE)
			if err != nil {
				fmt.Println("❌ Failed to open registry Run key:", err)
				return
			}
			defer k.Close()

			val, _, err := k.GetStringValue(regName)
			if err != nil || val == "" {
				fmt.Println("ℹ️ Autostart is already disabled.")
				return
			}

			if err := k.DeleteValue(regName); err != nil {
				fmt.Println("❌ Failed to disable autostart:", err)
				return
			}

			fmt.Println("✅ Autostart disabled successfully.")
		},
	}

	autostartCmd.AddCommand(enableCmd)
	autostartCmd.AddCommand(disableCmd)
	return autostartCmd
}
