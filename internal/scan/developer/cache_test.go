package developer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDeveloperCachesExcludesWorkspacesAndUserData(t *testing.T) {
	home := t.TempDir()
	cache := filepath.Join(home, ".npm", "_cacache")
	goBuildCache := filepath.Join(home, ".cache", "go-build")
	workspace := filepath.Join(home, "go", "src", "project")
	for _, directory := range []string{cache, goBuildCache, workspace} {
		if err := os.MkdirAll(directory, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(cache, "index"), []byte("cache"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(goBuildCache, "build"), []byte("build"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "main.go"), []byte("source"), 0600); err != nil {
		t.Fatal(err)
	}

	items, err := scanDeveloperCaches(home)
	if err != nil {
		t.Fatalf("scanDeveloperCaches: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("scanDeveloperCaches returned %d items, want 2", len(items))
	}
	for _, item := range items {
		if item.Tier != 0 {
			t.Errorf("unexpected cache tier: %#v", item)
		}
		if item.Path != filepath.Join(cache, "index") && item.Path != filepath.Join(goBuildCache, "build") {
			t.Errorf("scanner returned a non-cache path: %q", item.Path)
		}
	}
}
