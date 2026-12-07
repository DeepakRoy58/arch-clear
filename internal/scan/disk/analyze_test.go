package disk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAnalyzeMeasuresHomeEntriesWithoutFollowingSymlinks(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	outside := filepath.Join(root, "outside")
	for _, path := range []string{
		filepath.Join(home, "Documents"),
		filepath.Join(home, ".cache"),
		outside,
	} {
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for path, content := range map[string]string{
		filepath.Join(home, "Documents", "notes.txt"): "abc",
		filepath.Join(home, ".cache", "cache.bin"):    "12345",
		filepath.Join(outside, "private.bin"):         "this must not be counted",
		filepath.Join(home, "desktop.txt"):            "home",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(home, "outside-link")); err != nil {
		t.Fatal(err)
	}

	report, err := Analyze(home)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if report.TotalBytes <= 0 || report.AvailableBytes < 0 || report.UsedBytes < 0 {
		t.Fatalf("filesystem statistics = %+v", report)
	}
	if len(report.Entries) != 3 {
		t.Fatalf("entries = %+v, want three non-symlink home entries", report.Entries)
	}
	if got := report.Entries[0]; got.Name != ".cache" || got.Size != 5 || got.Files != 1 {
		t.Fatalf("largest entry = %+v, want .cache with one 5-byte file", got)
	}
	if got := report.Entries[1]; got.Name != "desktop.txt" || got.Size != 4 || got.Kind != "file" {
		t.Fatalf("top-level file entry = %+v, want desktop.txt with four bytes", got)
	}
	if got := report.Entries[2]; got.Name != "Documents" || got.Size != 3 || got.Files != 1 {
		t.Fatalf("documents entry = %+v, want one 3-byte file", got)
	}
	if report.Partial {
		t.Fatal("small home scan was unexpectedly marked partial")
	}
	if report.ScannedEntries != 6 {
		t.Fatalf("scanned entries = %d, want 6 including the skipped symlink", report.ScannedEntries)
	}
}

func TestAnalyzeRejectsInvalidRoots(t *testing.T) {
	for _, root := range []string{"", ".", "/does/not/exist"} {
		if _, err := Analyze(root); err == nil {
			t.Errorf("Analyze(%q) succeeded, want error", root)
		}
	}
}
