package browser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanBrowserCachesDoesNotIncludeProfiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	chromiumCache := filepath.Join(home, ".cache", "chromium", "Default", "Cache")
	firefoxCache := filepath.Join(home, ".cache", "mozilla", "firefox", "profile", "cache2")
	for _, directory := range []string{chromiumCache, firefoxCache} {
		if err := os.MkdirAll(directory, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(chromiumCache, "cache-entry"), []byte("chromium"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(firefoxCache, "cache-entry"), []byte("firefox"), 0600); err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(home, ".mozilla", "firefox", "profile")
	if err := os.MkdirAll(profile, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profile, "cookies.sqlite"), []byte("private profile data"), 0600); err != nil {
		t.Fatal(err)
	}
	chromiumProfile := filepath.Join(home, ".config", "chromium", "Default")
	if err := os.MkdirAll(chromiumProfile, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(chromiumProfile, "Cookies"), []byte("private profile data"), 0600); err != nil {
		t.Fatal(err)
	}

	items, err := ScanBrowserCaches()
	if err != nil {
		t.Fatalf("ScanBrowserCaches: %v", err)
	}
	expected := map[string]int64{
		filepath.Join(chromiumCache, "cache-entry"): 8,
		filepath.Join(firefoxCache, "cache-entry"):  7,
	}
	if len(items) != len(expected) {
		t.Fatalf("ScanBrowserCaches returned %d items, want %d", len(items), len(expected))
	}
	for _, item := range items {
		size, exists := expected[item.Path]
		if !exists {
			t.Errorf("scanner returned a non-cache path: %q", item.Path)
		}
		if item.Tier != 0 || item.Size != size {
			t.Errorf("unexpected browser cache item: %#v", item)
		}
		if item.Reason == "" {
			t.Errorf("browser cache item has no reason: %#v", item)
		}
	}
}
