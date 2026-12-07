package run

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"arch-clear/internal/plan"
)

func TestDemoPlanExecutorDoesNotRemoveItems(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keep-me")
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}

	p := plan.PlanFromItems([]plan.Item{{Path: path, Size: 7, Tier: 0, Reason: "fixture"}})
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = writer
	var progress []Progress
	err = NewDemoPlanExecutor().ExecutePlanWithProgress(p, func(step Progress) {
		progress = append(progress, step)
	})
	closeErr := writer.Close()
	os.Stdout = stdout
	if err != nil {
		t.Fatalf("execute demo plan: %v", err)
	}
	if closeErr != nil {
		t.Fatalf("close captured output: %v", closeErr)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read demo output: %v", err)
	}
	if got, want := string(output), "skipped: demo mode, nothing is removed\n"; got != want {
		t.Fatalf("demo output = %q, want %q", got, want)
	}
	if strings.Contains(string(output), path) {
		t.Fatal("demo output exposed a filesystem path")
	}
	if len(progress) != 1 || progress[0].Status != "skipped" || progress[0].Message != "demo mode, nothing is removed" {
		t.Fatalf("demo progress = %+v, want one skipped step", progress)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("demo executor changed the fixture: %v", err)
	}
}

func TestProductionExecutorRefusesFilesystemChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keep-me")
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}

	p := plan.PlanFromItems([]plan.Item{{Path: path, Size: 7, Tier: 0, Reason: "fixture"}})
	if err := NewPlanExecutor().ExecutePlan(p); !errors.Is(err, ErrProductionExecutorDisabled) {
		t.Fatalf("ExecutePlan() error = %v, want ErrProductionExecutorDisabled", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("production executor changed the fixture: %v", err)
	}
}

func TestProductionExecutorDoesNotEmitProgress(t *testing.T) {
	p := plan.PlanFromItems([]plan.Item{{Path: "/cache/fixture", Size: 7, Tier: 0}})
	var progress []Progress
	err := NewPlanExecutor().ExecutePlanWithProgress(p, func(step Progress) {
		progress = append(progress, step)
	})
	if !errors.Is(err, ErrProductionExecutorDisabled) {
		t.Fatalf("ExecutePlanWithProgress() error = %v, want disabled executor error", err)
	}
	if len(progress) != 0 {
		t.Fatalf("production progress = %+v, want none", progress)
	}
}

func TestHelperIsDisabledOnlyInDemoMode(t *testing.T) {
	t.Setenv("ARCH_CLEAR_DEMO", "1")
	if HelperEnabled() {
		t.Fatal("helper must be disabled in demo mode")
	}

	t.Setenv("ARCH_CLEAR_DEMO", "0")
	if !HelperEnabled() {
		t.Fatal("helper should be enabled outside demo mode")
	}
}
