package run

import (
	"os"
	"path/filepath"
	"testing"

	"arch-clear/internal/plan"
)

func TestDemoPlanExecutorDoesNotRemoveItems(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keep-me")
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}

	err := NewDemoPlanExecutor().ExecutePlan(&plan.Plan{
		Items: []plan.Item{{Path: path, Tier: 0}},
	})
	if err != nil {
		t.Fatalf("execute demo plan: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("demo executor changed the fixture: %v", err)
	}
}
