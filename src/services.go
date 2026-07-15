package main

import (
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

type serviceState struct {
	apachePID int
}

var state = &serviceState{}

func startCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start Apache and MySQL services",
		Run: func(cmd *cobra.Command, args []string) {
			startServices()
		},
	}
}

func stopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Gracefully stop Apache and MySQL services",
		Run: func(cmd *cobra.Command, args []string) {
			stopServices()
		},
	}
}

func stopServices() {
	fmt.Println("🛑 Stopping luma services...")

	// Graceful stop Apache — runs in console mode, not as a service
	if state.apachePID > 0 {
		// taskkill without /F sends CTRL_CLOSE -> graceful shutdown
		graceful := exec.Command("taskkill", "/PID", fmt.Sprintf("%d", state.apachePID))
		if err := graceful.Run(); err != nil {
			_ = exec.Command("taskkill", "/F", "/T", "/IM", "httpd.exe").Run()
		}
	} else {
		_ = exec.Command("taskkill", "/F", "/T", "/IM", "httpd.exe").Run()
	}
	fmt.Println("✅ Apache stopped.")

	// Gracefully stop MySQL using mysqladmin to protect database tables from corruption
	mysqlAdmin := filepath.Join(rootDir, "bin", "mysql", "current", "bin", "mysqladmin.exe")
	mysqlShutdown := exec.Command(mysqlAdmin, "-u", "root", "shutdown")

	if err := mysqlShutdown.Run(); err != nil {
		// Fallback to taskkill if mysqladmin fails or password is set
		_ = exec.Command("taskkill", "/IM", "mysqld.exe", "/F").Run()
		fmt.Println("⚠️  MySQL forced to stop.")
	} else {
		fmt.Println("✅ MySQL stopped gracefully.")
	}
}

func startServices() {
	fmt.Println("⚡ Starting luma services...")

	// 1. Start Apache Asynchronously
	apacheDir := filepath.Join(rootDir, "bin", "apache")
	apacheExe := filepath.Join(apacheDir, "bin", "httpd.exe")
	slashedRootDir := filepath.ToSlash(rootDir)
	slashedApacheDir := filepath.ToSlash(apacheDir)
	apacheCmd := exec.Command(apacheExe, "-d", slashedApacheDir, "-C", fmt.Sprintf("Define ROOT_DIR \"%s\"", slashedRootDir))
	apacheCmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000200, // CREATE_NO_WINDOW | CREATE_NEW_PROCESS_GROUP
	}
	if err := apacheCmd.Start(); err != nil {
		fmt.Printf("❌ Failed to start Apache: %v\n", err)
	} else {
		state.apachePID = apacheCmd.Process.Pid
		fmt.Println("✅ Apache is spinning up...")
	}

	// 2. Start MySQL Asynchronously using the current Symlink
	mysqlExe := filepath.Join(rootDir, "bin", "mysql", "current", "bin", "mysqld.exe")
	mysqlMyIni := filepath.Join(rootDir, "bin", "mysql", "current", "my.ini")
	mysqlDataDir := filepath.Join(rootDir, "bin", "mysql", "current", "data")

	// Wrap in cmd /c start /B to suppress console — mysqld.exe allocates own console
	mysqlCmd := exec.Command("cmd", "/c", "start", "/B", mysqlExe,
		"--defaults-file="+mysqlMyIni, "--datadir="+filepath.ToSlash(mysqlDataDir))
	mysqlCmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000200, // CREATE_NO_WINDOW | CREATE_NEW_PROCESS_GROUP
	}
	mysqlCmd.Stderr = io.Discard
	if err := mysqlCmd.Start(); err != nil {
		fmt.Printf("❌ Failed to start MySQL: %v\n", err)
	} else {
		fmt.Println("✅ MySQL is spinning up...")
	}
}

func restartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "restart",
		Short: "Restart Apache and MySQL services",
		Run: func(cmd *cobra.Command, args []string) {
			stopServices()
			startServices()
		},
	}
}

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check running status of services",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("🔍 Checking service statuses...")

			// Check Windows tasklist for processes
			out, _ := exec.Command("tasklist").Output()
			processes := string(out)

			if strings.Contains(processes, "httpd.exe") {
				fmt.Println("🟢 Apache: RUNNING")
			} else {
				fmt.Println("🔴 Apache: STOPPED")
			}

			if strings.Contains(processes, "mysqld.exe") {
				fmt.Println("🟢 MySQL:  RUNNING")
			} else {
				fmt.Println("🔴 MySQL:  STOPPED")
			}
		},
	}
}
