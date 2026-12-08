package api

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestJournalSizeParsesCommandOutput(t *testing.T) {
	previous := runCommand
	runCommand = func(_ context.Context, name string, args ...string) ([]byte, error) {
		if name != "journalctl" || args[0] != "--disk-usage" {
			t.Fatalf("unexpected command %s %v", name, args)
		}
		return []byte("Archived and active journals take up 1.5G in the file system.\n"), nil
	}
	t.Cleanup(func() { runCommand = previous })

	size, err := NewService(nil).JournalSize()
	if err != nil {
		t.Fatalf("JournalSize: %v", err)
	}
	if size != int64(1.5*1024*1024*1024) {
		t.Fatalf("size = %d, want 1.5 gib", size)
	}
}

func TestJournalSizeFallsBackToTheJournalDirectory(t *testing.T) {
	previous := runCommand
	runCommand = func(context.Context, string, ...string) ([]byte, error) {
		return nil, os.ErrNotExist
	}
	t.Cleanup(func() { runCommand = previous })
	previousDir := journalDirectory
	journalDirectory = t.TempDir()
	t.Cleanup(func() { journalDirectory = previousDir })
	if err := os.WriteFile(filepath.Join(journalDirectory, "system.journal"), make([]byte, 4096), 0o600); err != nil {
		t.Fatal(err)
	}

	size, err := NewService(nil).JournalSize()
	if err != nil {
		t.Fatalf("JournalSize: %v", err)
	}
	if size != 4096 {
		t.Fatalf("size = %d, want 4096", size)
	}
}

func TestParseJournalSizeHandlesMiB(t *testing.T) {
	if got := parseJournalSize("Archived and active journals take up 98.2M in the file system."); got != 102970163 {
		t.Fatalf("size = %d", got)
	}
	if got := parseJournalSize("no size here"); got != 0 {
		t.Fatalf("size = %d, want 0", got)
	}
}
