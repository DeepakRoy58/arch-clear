package health

import "testing"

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
