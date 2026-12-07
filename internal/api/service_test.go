package api

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanWithoutHomeDoesNotLogScanStarted(t *testing.T) {
	t.Setenv("HOME", " ")
	var stages []string
	service := NewService(func(stage string) {
		stages = append(stages, stage)
	})

	if _, err := service.Scan(); err == nil {
		t.Fatal("Scan accepted a missing home directory")
	}
	if len(stages) != 0 {
		t.Fatalf("scan stages = %v, want none", stages)
	}
}

func TestDemoModeReadsCurrentEnvironment(t *testing.T) {
	service := NewService(nil)
	t.Setenv("ARCH_CLEAR_DEMO", "1")
	if !service.DemoMode() {
		t.Fatal("DemoMode should be true when ARCH_CLEAR_DEMO=1")
	}
	t.Setenv("ARCH_CLEAR_DEMO", "0")
	if service.DemoMode() {
		t.Fatal("DemoMode should be false when ARCH_CLEAR_DEMO=0")
	}
}

func TestAnalyzeHomeMeasuresTheConfiguredHomeAndLogsScanStart(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "Documents"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "Documents", "note.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	var stages []string
	service := NewService(func(stage string) {
		stages = append(stages, stage)
	})

	report, err := service.AnalyzeHome()
	if err != nil {
		t.Fatalf("AnalyzeHome() error = %v", err)
	}
	if len(report.Entries) != 1 || report.Entries[0].Name != "Documents" || report.Entries[0].Size != 5 {
		t.Fatalf("AnalyzeHome() entries = %+v, want Documents with 5 bytes", report.Entries)
	}
	if len(stages) != 1 || stages[0] != "scan_started" {
		t.Fatalf("logged stages = %v, want [scan_started]", stages)
	}
}
