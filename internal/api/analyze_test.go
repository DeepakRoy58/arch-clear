package api

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestAnalyzeFolderMeasuresChildren(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "big"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "small"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "big", "a"), make([]byte, 400), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "big", "b"), make([]byte, 200), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "small", "c"), make([]byte, 100), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "x"), make([]byte, 5000), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}

	report, err := NewService(nil).AnalyzeFolder(root)
	if err != nil {
		t.Fatalf("AnalyzeFolder: %v", err)
	}
	if len(report.Entries) != 2 {
		t.Fatalf("entries = %+v, want 2 without the symlink", report.Entries)
	}
	if report.Entries[0].Name != "big" || report.Entries[0].Size != 600 || report.Entries[0].Files != 2 {
		t.Fatalf("first entry = %+v", report.Entries[0])
	}
	if report.Total != 700 {
		t.Fatalf("total = %d, want 700", report.Total)
	}
	if report.FreeBytes <= 0 {
		t.Fatalf("free bytes = %d", report.FreeBytes)
	}
}

func TestAnalyzeFolderRejectsSymlinkAndRelativePaths(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	service := NewService(nil)
	if _, err := service.AnalyzeFolder(link); err == nil {
		t.Fatal("AnalyzeFolder accepted a symlink")
	}
	if _, err := service.AnalyzeFolder("relative/path"); err == nil {
		t.Fatal("AnalyzeFolder accepted a relative path")
	}
}

func TestAnalyzeFolderWithoutSandboxUsesRealHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ARCH_CLEAR_HOME", "")
	report, err := NewService(nil).AnalyzeFolder("")
	if err != nil {
		t.Fatalf("AnalyzeFolder: %v", err)
	}
	if report.Path != home {
		t.Fatalf("root = %q, want the real home %q", report.Path, home)
	}
}

func TestMeasureStopsWhenCancelled(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a"), make([]byte, 100), 0o600); err != nil {
		t.Fatal(err)
	}
	var info os.FileInfo
	info, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	device := uint64(info.Sys().(*syscall.Stat_t).Dev)
	size, files := measure(root, device, func() bool { return true })
	if size != 0 || files != 0 {
		t.Fatalf("cancelled measure = %d bytes, %d files, want 0", size, files)
	}
}

func TestFolderMtimeChanges(t *testing.T) {
	root := t.TempDir()
	service := NewService(nil)
	before, err := service.FolderMtime(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "new"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	after, err := service.FolderMtime(root)
	if err != nil {
		t.Fatal(err)
	}
	if after <= before {
		t.Fatalf("mtime did not change: %d then %d", before, after)
	}
}

func TestAnalyzeProgressReturnsAPartialCopy(t *testing.T) {
	service := NewService(nil)
	service.setProgress(FolderReport{
		Path: "/fixture", Total: 10, Running: true,
		Entries: []FolderEntry{{Name: "a", Path: "/fixture/a", Size: 10}},
	})
	partial := service.AnalyzeProgress()
	if !partial.Running || partial.Total != 10 || len(partial.Entries) != 1 {
		t.Fatalf("partial = %+v", partial)
	}
	partial.Entries[0].Name = "changed"
	if service.AnalyzeProgress().Entries[0].Name != "a" {
		t.Fatal("progress must be returned as a copy")
	}

	root := t.TempDir()
	if _, err := service.AnalyzeFolder(root); err != nil {
		t.Fatal(err)
	}
	final := service.AnalyzeProgress()
	if final.Running || final.Path != root {
		t.Fatalf("final progress = %+v", final)
	}
}
