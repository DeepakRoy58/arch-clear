package pacman

import (
	"arch-clear/internal/plan"
	"os"
	"path/filepath"
	"testing"
)

func TestScanCacheAtListsPackageArchivesReadOnly(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"arch-clear-1.0-1-x86_64.pkg.tar.zst": "archive",
		"partial.pkg.tar.xz.part":             "part",
		"notes.txt":                           "ignore",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "directory.pkg.tar.zst"), 0700); err != nil {
		t.Fatal(err)
	}

	items, err := scanCacheAt(root)
	if err != nil {
		t.Fatalf("scanCacheAt: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("scanCacheAt returned %d items, want 2", len(items))
	}
	for _, item := range items {
		if item.Tier != 1 || item.Size <= 0 || item.Reason != "review package cache archive" {
			t.Errorf("unexpected package cache item: %#v", item)
		}
		data, err := os.ReadFile(item.Path)
		if err != nil {
			t.Fatalf("read unchanged archive %q: %v", filepath.Base(item.Path), err)
		}
		if len(data) != int(item.Size) {
			t.Errorf("scanner changed archive %q", filepath.Base(item.Path))
		}
	}
}

func TestScanCacheAtRejectsUnreadableRoot(t *testing.T) {
	if _, err := scanCacheAt(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("scanCacheAt accepted a missing cache root")
	}
}

func TestScanCacheAtRejectsSymlinkRoot(t *testing.T) {
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "package-cache")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := scanCacheAt(link); err == nil {
		t.Fatal("scanCacheAt accepted a symlink root")
	}
}

func TestKeepNewestKeepsVersionsPerPackage(t *testing.T) {
	items := []plan.Item{
		{Path: "/var/cache/pacman/pkg/firefox-127.0-1-x86_64.pkg.tar.zst"},
		{Path: "/var/cache/pacman/pkg/firefox-128.0-1-x86_64.pkg.tar.zst"},
		{Path: "/var/cache/pacman/pkg/firefox-129.0-1-x86_64.pkg.tar.zst"},
		{Path: "/var/cache/pacman/pkg/editor-1.0-1-x86_64.pkg.tar.zst"},
		{Path: "/var/cache/pacman/pkg/editor-2.0-1-x86_64.pkg.tar.zst"},
	}
	kept := KeepNewest(items, 1)
	paths := make([]string, 0, len(kept))
	for _, item := range kept {
		paths = append(paths, filepath.Base(item.Path))
	}
	want := []string{"editor-1.0-1-x86_64.pkg.tar.zst", "firefox-127.0-1-x86_64.pkg.tar.zst", "firefox-128.0-1-x86_64.pkg.tar.zst"}
	if len(paths) != len(want) {
		t.Fatalf("kept = %v, want %v", paths, want)
	}
	for index := range want {
		if paths[index] != want[index] {
			t.Fatalf("kept = %v, want %v", paths, want)
		}
	}
	if got := KeepNewest(items[:2], 3); len(got) != 0 {
		t.Fatalf("keeping 3 of 2 archives removed %v", got)
	}
}
