package api

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"arch-clear/internal/plan"
	"arch-clear/internal/run"
	"arch-clear/internal/settings"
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

func TestExecuteCleanupRemovesSelectedItemsOutsideDemoMode(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ARCH_CLEAR_DEMO", "0")
	path := filepath.Join(home, ".cache", "arch-clear-fixture", "keep-me")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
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
	if err != nil {
		t.Fatalf("ExecuteCleanup() error = %v", err)
	}
	if !result.Finished {
		t.Fatal("production execution did not report completion")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("production execution left the fixture behind: %v", err)
	}
}

type fixtureRemovingExecutor struct {
	path  string
	calls int
}

func (e *fixtureRemovingExecutor) ExecutePlanWithProgress(p *plan.Plan, report func(run.Progress)) error {
	if err := p.Validate(); err != nil {
		return err
	}
	e.calls++
	for index, item := range p.Items {
		if item.Path != e.path {
			return errors.New("fake executor received a non-fixture path")
		}
		if err := os.Remove(item.Path); err != nil {
			return err
		}
		report(run.Progress{Index: index + 1, Total: len(p.Items), Status: "removed", Message: "temporary test fixture removed"})
	}
	return nil
}

func TestExecuteCleanupRevalidatesHashAndEmitsFakeRunnerProgress(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ARCH_CLEAR_DEMO", "0")
	path := filepath.Join(t.TempDir(), "fixture-only")
	if err := os.WriteFile(path, []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	service := NewService(nil)
	service.scanItems = func() ([]plan.Item, error) {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		return []plan.Item{{Path: path, Size: info.Size(), Tier: 0}}, nil
	}
	fake := &fixtureRemovingExecutor{path: path}
	service.executor = func() run.Executor { return fake }
	var emitted []run.Progress
	service.SetProgressEmitter(func(step run.Progress) { emitted = append(emitted, step) })

	preview, err := service.PreviewCleanup([]string{path})
	if err != nil {
		t.Fatalf("PreviewCleanup() error = %v", err)
	}
	if err := os.WriteFile(path, []byte("changed fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ExecuteCleanup([]string{path}, preview.PlanHash); err == nil {
		t.Fatal("ExecuteCleanup() accepted a stale preview hash")
	}
	if fake.calls != 0 {
		t.Fatal("executor ran for a stale plan")
	}
	freshPreview, err := service.PreviewCleanup([]string{path})
	if err != nil {
		t.Fatalf("refresh PreviewCleanup(): %v", err)
	}
	result, err := service.ExecuteCleanup([]string{path}, freshPreview.PlanHash)
	if err != nil {
		t.Fatalf("ExecuteCleanup() error = %v", err)
	}
	if !result.Finished || result.PlanHash != freshPreview.PlanHash || len(result.Steps) != 1 {
		t.Fatalf("cleanup result = %+v, want finished one-step result", result)
	}
	if len(emitted) != 1 || emitted[0] != result.Steps[0] {
		t.Fatalf("emitted progress = %+v, result steps = %+v", emitted, result.Steps)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fake executor left temporary fixture: %v", err)
	}
}

func TestDemoCleanupSkipsWithoutRemovingFixture(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ARCH_CLEAR_DEMO", "1")
	path := filepath.Join(t.TempDir(), "keep-in-demo")
	if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	service := NewService(nil)
	service.scanItems = func() ([]plan.Item, error) {
		return []plan.Item{{Path: path, Size: 7, Tier: 0}}, nil
	}
	preview, err := service.PreviewCleanup([]string{path})
	if err != nil {
		t.Fatalf("PreviewCleanup() error = %v", err)
	}
	result, err := service.ExecuteCleanup([]string{path}, preview.PlanHash)
	if err != nil {
		t.Fatalf("ExecuteCleanup() error = %v", err)
	}
	if !result.Finished || len(result.Steps) != 1 || result.Steps[0].Status != "skipped" ||
		result.Steps[0].Message != "demo mode, nothing is removed" {
		t.Fatalf("demo result = %+v, want one skipped step", result)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("demo mode changed the fixture: %v", err)
	}
	if run.HelperEnabled() {
		t.Fatal("helper must not start in demo mode")
	}
}

func TestExecutorFollowsReviewItemSetting(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ARCH_CLEAR_DEMO", "0")
	for _, action := range []string{"trash", "delete"} {
		current, err := settings.Load()
		if err != nil {
			t.Fatal(err)
		}
		current.ReviewItems = action
		if err := settings.Save(current); err != nil {
			t.Fatal(err)
		}
		executor, ok := NewService(nil).executor().(*run.PlanExecutor)
		if !ok {
			t.Fatalf("%s executor is not a plan executor", action)
		}
		if got := executor.TrashReview; got != (action == "trash") {
			t.Fatalf("review action %s gave TrashReview=%t", action, got)
		}
	}
}
