package api

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"arch-clear/internal/plan"
	"arch-clear/internal/run"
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

func TestPreviewCleanupHashesOnlyFreshSelectedItems(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	item := plan.Item{Path: filepath.Join(t.TempDir(), "cache-entry"), Size: 19, Tier: 1, Reason: "review"}
	service := NewService(nil)
	service.scanItems = func() ([]plan.Item, error) {
		return []plan.Item{item}, nil
	}

	preview, err := service.PreviewCleanup([]string{item.Path})
	if err != nil {
		t.Fatalf("PreviewCleanup() error = %v", err)
	}
	expectedHash, err := plan.PlanFromItems([]plan.Item{item}).Hash()
	if err != nil {
		t.Fatalf("hash expected plan: %v", err)
	}
	if preview.PlanHash != expectedHash || preview.TotalSize != item.Size || len(preview.Items) != 1 {
		t.Fatalf("preview = %+v, want one item with hash %q", preview, expectedHash)
	}
	if _, err := service.PreviewCleanup([]string{item.Path, item.Path}); err == nil {
		t.Fatal("PreviewCleanup() accepted duplicate selected paths")
	}
	if _, err := service.PreviewCleanup([]string{"/stale/item"}); err == nil {
		t.Fatal("PreviewCleanup() accepted an item missing from the fresh scan")
	}
}

func TestExecuteCleanupDoesNotRemoveItemsOutsideDemoMode(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ARCH_CLEAR_DEMO", "0")
	path := filepath.Join(t.TempDir(), "keep-me")
	if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	item := plan.Item{Path: path, Size: 7, Tier: 0, Reason: "fixture"}
	service := NewService(nil)
	service.scanItems = func() ([]plan.Item, error) { return []plan.Item{item}, nil }
	preview, err := service.PreviewCleanup([]string{path})
	if err != nil {
		t.Fatalf("PreviewCleanup() error = %v", err)
	}

	result, err := service.ExecuteCleanup([]string{path}, preview.PlanHash)
	if !errors.Is(err, run.ErrProductionExecutorDisabled) {
		t.Fatalf("ExecuteCleanup() error = %v, want disabled executor error", err)
	}
	if result.Finished {
		t.Fatal("disabled production execution reported completion")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("production execution changed the fixture: %v", err)
	}
}
