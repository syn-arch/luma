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

        // Tentukan path absolut ke luma-tray.exe
        // Jika luma.exe dijalankan dari root, berarti luma-tray.exe ada di folder "build"
        trayPath := filepath.Join(root, "build", "luma-tray.exe")

        // Tulis VBS secara dinamis dengan target path yang absolut + argumen "tray"
        vbsContent := fmt.Sprintf(`Set shell = CreateObject("WScript.Shell")
shell.Run """%s"" tray", 0, False
`, trayPath)

        err = os.WriteFile(vbsPath, []byte(vbsContent), 0644)
        if err != nil {
            fmt.Println("❌ Failed to create VBS script:", err)
            return
        }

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
			k, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.SET_VALUE|registry.QUERY_VALUE)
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
