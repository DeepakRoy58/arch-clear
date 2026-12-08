package developer

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanAISessionsFiltersByAge(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, ".claude", "projects")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(root, "old.jsonl")
	recent := filepath.Join(root, "recent.jsonl")
	if err := os.WriteFile(old, []byte("old session"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(recent, []byte("recent session"), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	past := now.Add(-120 * 24 * time.Hour)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}

	items, err := scanAISessions(home, 90, now)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(items) != 1 || items[0].Path != old || items[0].Tier != 1 {
		t.Fatalf("items = %+v, want only the old session", items)
	}
	if items[0].Reason != "review ai session older than 90 days" {
		t.Fatalf("reason = %q", items[0].Reason)
	}
}
