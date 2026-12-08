package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallDesktopEntryWritesAndRemovesTheRealFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	service := NewService(nil)
	entry := filepath.Join(home, ".local/share/applications/arch-clear.desktop")

	if status, err := service.InstallDesktopEntry(true); err != nil || status != "installed" {
		t.Fatalf("install = %q, %v", status, err)
	}
	data, err := os.ReadFile(entry)
	if err != nil {
		t.Fatalf("desktop entry missing: %v", err)
	}
	if !strings.Contains(string(data), "[Desktop Entry]") || !strings.Contains(string(data), "Exec=") {
		t.Fatalf("desktop entry content = %q", data)
	}
	if report := service.HealthReport(); report.DesktopEntry != "installed" {
		t.Fatalf("health after install = %q", report.DesktopEntry)
	}

	if status, err := service.InstallDesktopEntry(false); err != nil || status != "not installed" {
		t.Fatalf("remove = %q, %v", status, err)
	}
	if _, err := os.Stat(entry); !os.IsNotExist(err) {
		t.Fatalf("desktop entry survived removal: %v", err)
	}
	if report := service.HealthReport(); report.DesktopEntry != "not installed" {
		t.Fatalf("health after removal = %q", report.DesktopEntry)
	}
}
