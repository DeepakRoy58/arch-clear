package health

import (
	"os"
	"path/filepath"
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

func TestPolkitAgent(t *testing.T) {
	if got := polkitAgent([]string{"bash", "polkitd", "zsh"}); got != Missing {
		t.Fatalf("daemon only = %q, want missing", got)
	}
	if got := polkitAgent([]string{"bash", "polkitd", "polkit-gnome-au"}); got != Running {
		t.Fatalf("with agent = %q, want running", got)
	}
}

func TestPkexec(t *testing.T) {
	missing := func(string) (string, error) { return "", os.ErrNotExist }
	found := func(name string) (string, error) { return "/usr/bin/" + name, nil }
	if got := binary("pkexec", missing); got != Missing {
		t.Fatalf("missing = %q", got)
	}
	if got := binary("pkexec", found); got != Found {
		t.Fatalf("found = %q", got)
	}
}

func TestPacmanLock(t *testing.T) {
	if got := pacmanLockAt(filepath.Join(t.TempDir(), "db.lck")); got != Free {
		t.Fatalf("absent lock = %q, want free", got)
	}
	lock := filepath.Join(t.TempDir(), "db.lck")
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := pacmanLockAt(lock); got != Locked {
		t.Fatalf("present lock = %q, want locked", got)
	}
}

func TestGraphicsLibs(t *testing.T) {
	root := t.TempDir()
	if got := graphicsLibsIn([]string{filepath.Join(root, "libgtk-3.so*")}); got != Missing {
		t.Fatalf("absent = %q, want missing", got)
	}
	if err := os.WriteFile(filepath.Join(root, "libgtk-3.so.0"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := graphicsLibsIn([]string{filepath.Join(root, "libgtk-3.so*")}); got != Found {
		t.Fatalf("present = %q, want found", got)
	}
}

func TestReasonExplainsEachFailure(t *testing.T) {
	good := Report{PolkitAgent: Running, Pkexec: Found, PacmanLock: Free, GraphicsLibs: Found}
	if line, hint := Reason(good); line != "" || hint != "" {
		t.Fatalf("healthy report has a reason: %q %q", line, hint)
	}
	for _, report := range []Report{
		{PolkitAgent: Missing, Pkexec: Found, PacmanLock: Free, GraphicsLibs: Found},
		{PolkitAgent: Running, Pkexec: Missing, PacmanLock: Free, GraphicsLibs: Found},
		{PolkitAgent: Running, Pkexec: Found, PacmanLock: Locked, GraphicsLibs: Found},
		{PolkitAgent: Running, Pkexec: Found, PacmanLock: Free, GraphicsLibs: Missing},
	} {
		line, hint := Reason(report)
		if line == "" || hint == "" || strings.Contains(line, "unknown") {
			t.Fatalf("report %+v gave %q %q", report, line, hint)
		}
	}
}
