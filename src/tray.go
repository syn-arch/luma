package main

import (
	_ "embed" // Wajib diimport
	"os/exec"
	"strings"
	"time"

	"github.com/getlantern/systray"
	"github.com/spf13/cobra"
)

// Menanamkan file icon langsung ke dalam binary aplikasi.
// Pastikan file luma.ico berada di dalam folder 'assets' relatif terhadap file main.go ini.
//go:embed assets/luma.ico
var iconBytes []byte

func trayCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tray",
		Short: "Start Luma tray icon (background controller)",
		Run: func(cmd *cobra.Command, args []string) {
			systray.Run(onTrayReady, onTrayExit)
		},
	}
}

func onTrayReady() {
	// Langsung pasang icon dari memory embedded
	if len(iconBytes) > 0 {
		systray.SetIcon(iconBytes)
	}
	systray.SetTooltip("Luma — local dev server")

	mStart := systray.AddMenuItem("▶ Start", "Start Apache + MySQL")
	mStop := systray.AddMenuItem("■ Stop", "Stop Apache + MySQL")
	systray.AddSeparator()
	mOpen := systray.AddMenuItem("🌐 Open Localhost", "Open http://localhost/")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("✕ Quit Tray", "Quit tray (services keep running)")

	refresh := func() {
		out, _ := exec.Command("tasklist").Output()
		p := string(out)
		hasApache := strings.Contains(p, "httpd.exe")
		hasMysql := strings.Contains(p, "mysqld.exe")
		if hasApache {
			mStart.Disable()
			mStop.Enable()
		} else {
			mStart.Enable()
			mStop.Disable()
		}
		var ap, my string
		if hasApache {
			ap = "🟢RUNNING"
		} else {
			ap = "🔴STOPPED"
		}
		if hasMysql {
			my = "🟢RUNNING"
		} else {
			my = "🔴STOPPED"
		}
		systray.SetTooltip("Luma — Apache: " + ap + " | MySQL: " + my)
	}

	go func() {
		for {
			select {
			case <-mStart.ClickedCh:
				startServices()
				refresh()
			case <-mStop.ClickedCh:
				stopServices()
				refresh()
			case <-mOpen.ClickedCh:
				_ = exec.Command("cmd", "/c", "start", "http://localhost/").Start()
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()

	startServices()
	// Poll until MySQL appears in tasklist (up to ~5s)
	for i := 0; i < 10; i++ {
		out, _ := exec.Command("tasklist").Output()
		if strings.Contains(string(out), "mysqld.exe") {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	refresh()
}

func onTrayExit() {}
