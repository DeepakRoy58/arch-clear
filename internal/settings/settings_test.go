package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func withConfigDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", t.TempDir())
	return dir
}

func TestLoadReturnsDefaultsWhenMissing(t *testing.T) {
	withConfigDir(t)
	got, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.ReviewItems != "trash" || got.AISessionDays != 90 || got.PackageCacheKeep != 2 || got.ReduceMotion != "system" {
		t.Fatalf("defaults = %+v", got)
	}
}

func TestSaveLoadRoundTripAndReset(t *testing.T) {
	dir := withConfigDir(t)
	want := Settings{
		ReviewItems:      "delete",
		AISessionDays:    30,
		PackageCacheKeep: 3,
		ProjectRoots:     []string{"/work/b", "/work/a", "/work/a"},
		ReduceMotion:     "on",
	}
	if err := Save(want); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.ReviewItems != "delete" || got.AISessionDays != 30 || got.PackageCacheKeep != 3 || got.ReduceMotion != "on" {
		t.Fatalf("round trip = %+v", got)
	}
	if len(got.ProjectRoots) != 2 || got.ProjectRoots[0] != "/work/a" {
		t.Fatalf("roots = %v, want sorted and de-duplicated", got.ProjectRoots)
	}
	info, err := os.Stat(filepath.Join(dir, "arch-clear", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("settings mode = %v", info.Mode().Perm())
	}
	if err := Reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "arch-clear", "settings.json")); !os.IsNotExist(err) {
		t.Fatalf("settings survived reset: %v", err)
	}
	after, err := Load()
	if err != nil || after.ReviewItems != "trash" {
		t.Fatalf("post-reset load = %+v, %v", after, err)
	}
}

func TestSaveRejectsInvalidValues(t *testing.T) {
	withConfigDir(t)
	for _, bad := range []Settings{
		{ReviewItems: "shred", AISessionDays: 90, PackageCacheKeep: 2, ReduceMotion: "system"},
		{ReviewItems: "trash", AISessionDays: 7, PackageCacheKeep: 2, ReduceMotion: "system"},
		{ReviewItems: "trash", AISessionDays: 90, PackageCacheKeep: 4, ReduceMotion: "system"},
		{ReviewItems: "trash", AISessionDays: 90, PackageCacheKeep: 2, ReduceMotion: "always"},
		{ReviewItems: "trash", AISessionDays: 90, PackageCacheKeep: 2, ReduceMotion: "system", ProjectRoots: []string{"relative"}},
	} {
		if err := Save(bad); err == nil {
			t.Fatalf("Save(%+v) accepted invalid values", bad)
		}
	}
}
