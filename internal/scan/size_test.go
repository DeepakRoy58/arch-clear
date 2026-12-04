package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirectorySizeCountsFilesAndDoesNotFollowSymlinks(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "one"), []byte("12345"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "nested", "two"), []byte("1234567"), 0600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("should not count"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}

	got, err := DirectorySize(root)
	if err != nil {
		t.Fatalf("DirectorySize: %v", err)
	}
	if got != 12 {
		t.Fatalf("DirectorySize = %d, want 12", got)
	}
}

func TestItemsAtListsOnlyRegularFilesAndDirectories(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "group")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "nested"), []byte("1234"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "single"), []byte("123"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(directory, filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}

	items, err := ItemsAt(root, "fixture cache", 1)
	if err != nil {
		t.Fatalf("ItemsAt: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("ItemsAt returned %d items, want 2", len(items))
	}
	if items[0].Path != directory || items[0].Size != 4 || items[1].Path != filepath.Join(root, "single") || items[1].Size != 3 {
		t.Fatalf("unexpected cache items: %#v", items)
	}
	if items[0].Tier != 1 || items[0].Reason != "fixture cache" {
		t.Fatalf("cache item metadata was not preserved: %#v", items[0])
	}
}

func TestDirectorySizeRejectsSymlinkRoot(t *testing.T) {
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := DirectorySize(link); err == nil {
		t.Fatal("DirectorySize accepted a symlink root")
	}
}
