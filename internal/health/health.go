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
	PolkitAgent  string `json:"polkitAgent"`
	Pkexec       string `json:"pkexec"`
	PacmanLock   string `json:"pacmanLock"`
	GraphicsLibs string `json:"graphicsLibs"`
	DesktopEntry string `json:"desktopEntry"`
}

const (
	Running      = "running"
	Missing      = "missing"
	Found        = "found"
	Free         = "free"
	Locked       = "locked"
	Installed    = "installed"
	NotInstalled = "not installed"
)

// Reason returns the plain failure line for a check, or an empty string when it passes.
func Reason(report Report) (string, string) {
	if report.PolkitAgent != Running {
		return "no polkit agent is running, root items are locked", "start a polkit authentication agent such as polkit-gnome"
	}
	if report.Pkexec != Found {
		return "pkexec is missing, root items are locked", "install polkit, it provides pkexec"
	}
	if report.PacmanLock != Free {
		return "pacman is busy, package removals are locked", "wait for the running pacman transaction to finish"
	}
	if report.GraphicsLibs != Found {
		return "graphics libraries are missing, the window may not render", "install webkit2gtk-4.1 and gtk3"
	}
	return "", ""
}

// Check runs every read-only check once.
func Check() Report {
	home, _ := os.UserHomeDir()
	return Report{
		PolkitAgent:  polkitAgent(readProcessNames()),
		Pkexec:       binary("pkexec", exec.LookPath),
		PacmanLock:   pacmanLockAt("/var/lib/pacman/db.lck"),
		GraphicsLibs: graphicsLibsIn([]string{"/usr/lib/libwebkit2gtk-4.1.so*", "/usr/lib/libgtk-3.so*", "/usr/lib/libgtk-4.so*"}),
		DesktopEntry: desktopEntryAt(filepath.Join(home, ".local/share/applications/arch-clear.desktop")),
	}
}

func binary(name string, lookPath func(string) (string, error)) string {
	if _, err := lookPath(name); err == nil {
		return Found
	}
	return Missing
}

func readProcessNames() []string {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "comm"))
		if err != nil {
			continue
		}
		names = append(names, strings.TrimSpace(string(data)))
	}
	return names
}

func polkitAgent(comms []string) string {
	for _, comm := range comms {
		if comm == "polkitd" {
			continue
		}
		if strings.Contains(comm, "polkit") {
			return Running
		}
	}
	return Missing
}

func pacmanLockAt(lock string) string {
	if _, err := os.Stat(lock); err == nil {
		return Locked
	}
	return Free
}

func graphicsLibsIn(patterns []string) string {
	for _, pattern := range patterns {
		if matches, _ := filepath.Glob(pattern); len(matches) > 0 {
			return Found
		}
	}
	return Missing
}

func desktopEntryAt(path string) string {
	if _, err := os.Stat(path); err == nil {
		return Installed
	}
	return NotInstalled
}
