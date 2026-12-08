package health

import (
	"strings"
	"testing"
)

func TestCheckReturnsKnownWords(t *testing.T) {
	report := Check()
	allowed := map[string]bool{
		Running: true, Missing: true, Found: true, Free: true, Locked: true, Installed: true, NotInstalled: true,
	}
	for name, value := range map[string]string{
		"polkit agent": report.PolkitAgent,
		"pkexec":       report.Pkexec,
		"pacman lock":  report.PacmanLock,
		"graphics":     report.GraphicsLibs,
		"desktop":      report.DesktopEntry,
	} {
		if !allowed[value] {
			t.Fatalf("%s = %q, not a known status", name, value)
		}
	}
}

func TestFailedUnitsIsAlwaysExplained(t *testing.T) {
	report := Check()
	if report.FailedUnits != "none" && !strings.HasSuffix(report.FailedUnits, " failed") && report.FailedUnits != Missing {
		t.Fatalf("failed units = %q, want none, a count or missing", report.FailedUnits)
	}
	if report.JournalSize < 0 {
		t.Fatalf("journal size = %d", report.JournalSize)
	}
}
