// Package health reports read-only linux readiness checks.
package health

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Report holds one status word per check.
type Report struct {
	PolkitAgent    string `json:"polkitAgent"`
	Pkexec         string `json:"pkexec"`
	PacmanLock     string `json:"pacmanLock"`
	GraphicsLibs   string `json:"graphicsLibs"`
	DesktopEntry   string `json:"desktopEntry"`
}

const (
	Running     = "running"
	Missing     = "missing"
	Found       = "found"
	Free        = "free"
	Locked      = "locked"
	Installed   = "installed"
	NotInstalled = "not installed"
)

// Check runs every read-only check once.
func Check() Report {
	return Report{
		PolkitAgent:  polkitAgent(),
		Pkexec:       binary("pkexec"),
		PacmanLock:   pacmanLock(),
		GraphicsLibs: graphicsLibs(),
		DesktopEntry: desktopEntry(),
	}
}

func binary(name string) string {
	if _, err := exec.LookPath(name); err == nil {
		return Found
	}
	return Missing
}

func polkitAgent() string {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return Missing
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "comm"))
		if err != nil {
			continue
		}
		comm := strings.TrimSpace(string(data))
		if strings.Contains(comm, "polkit") && !strings.HasPrefix(comm, "polkitd") {
			return Running
		}
		if comm == "polkit-gnome-au" || comm == "lxpolkit" || comm == "xfce-polkit" {
			return Running
		}
	}
	if _, err := os.Stat("/usr/lib/polkit-1/polkitd"); err == nil {
		return Missing
	}
	return Missing
}

func pacmanLock() string {
	if _, err := os.Stat("/var/lib/pacman/db.lck"); err == nil {
		return Locked
	}
	return Free
}

func graphicsLibs() string {
	patterns := []string{
		"/usr/lib/libwebkit2gtk-4.1.so*",
		"/usr/lib/libgtk-3.so*",
		"/usr/lib/libgtk-4.so*",
	}
	for _, pattern := range patterns {
		if matches, _ := filepath.Glob(pattern); len(matches) > 0 {
			return Found
		}
	}
	return Missing
}

func desktopEntry() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return NotInstalled
	}
	if _, err := os.Stat(filepath.Join(home, ".local/share/applications/arch-clear.desktop")); err == nil {
		return Installed
	}
	return NotInstalled
}
