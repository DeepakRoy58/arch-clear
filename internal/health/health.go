// Package health reports read-only linux readiness checks.
package health

import (
	"fmt"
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
	FailedUnits  string `json:"failedUnits"`
	JournalSize  int64  `json:"journalSize"`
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

// Check runs every read-only check once.
func Check() Report {
	return Report{
		PolkitAgent:  polkitAgent(),
		Pkexec:       binary("pkexec"),
		PacmanLock:   pacmanLock(),
		GraphicsLibs: graphicsLibs(),
		DesktopEntry: desktopEntry(),
		FailedUnits:  failedUnits(),
		JournalSize:  journalSize(),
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

func failedUnits() string {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return Missing
	}
	output, err := exec.Command("systemctl", "--failed", "--no-legend", "--plain").Output()
	if err != nil {
		return Missing
	}
	count := 0
	for _, line := range strings.Split(string(output), "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	if count == 0 {
		return "none"
	}
	return fmt.Sprintf("%d failed", count)
}

func journalSize() int64 {
	if _, err := exec.LookPath("journalctl"); err != nil {
		return 0
	}
	output, err := exec.Command("journalctl", "--disk-usage").Output()
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(output))
	for index, field := range fields {
		if field == "up" && index+1 < len(fields) {
			return parseHumanBytes(fields[index+1])
		}
	}
	return 0
}

func parseHumanBytes(text string) int64 {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0
	}
	multiplier := int64(1)
	switch text[len(text)-1] {
	case 'K':
		multiplier = 1024
	case 'M':
		multiplier = 1024 * 1024
	case 'G':
		multiplier = 1024 * 1024 * 1024
	case 'T':
		multiplier = 1024 * 1024 * 1024 * 1024
	}
	if multiplier != 1 {
		text = text[:len(text)-1]
	}
	var value float64
	if _, err := fmt.Sscanf(text, "%f", &value); err != nil {
		return 0
	}
	return int64(value * float64(multiplier))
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
