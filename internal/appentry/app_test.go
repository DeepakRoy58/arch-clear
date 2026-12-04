package appentry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDemoModeHelperIsDisabled(t *testing.T) {
	t.Setenv("ARCH_CLEAR_DEMO", "1")
	if got := Run([]string{"helper"}); got != 1 {
		t.Fatalf("Run(helper) = %d, want 1", got)
	}
}

func TestUnknownArgumentReturnsUsageStatus(t *testing.T) {
	if got := Run([]string{"--unknown"}); got != 2 {
		t.Fatalf("Run(--unknown) = %d, want 2", got)
	}
}

func TestDemoHelperDoesNotTouchFiles(t *testing.T) {
	t.Setenv("ARCH_CLEAR_DEMO", "1")
	path := filepath.Join(t.TempDir(), "sentinel")
	if err := os.WriteFile(path, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := Run([]string{"helper"}); got != 1 {
		t.Fatalf("Run(helper) = %d, want 1", got)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read helper sentinel: %v", err)
	}
	if string(data) != "unchanged" {
		t.Fatal("demo helper changed the sentinel")
	}
}

func TestStartupLogContainsOnlyRealStages(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	logPath := filepath.Join(home, ".local", "state", "arch-clear", "arch-clear.log")
	if err := os.MkdirAll(filepath.Dir(logPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(logPath, []byte("stale fake entry\n"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := logStage("start"); err != nil {
		t.Fatal(err)
	}
	if err := logStage("window_created"); err != nil {
		t.Fatal(err)
	}
	if err := logStage("invented_stage"); err == nil {
		t.Fatal("unknown stages must not be written")
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "start\nwindow_created\n"; got != want {
		t.Fatalf("startup log = %q, want %q", got, want)
	}
	if strings.Contains(string(data), home) {
		t.Fatal("startup log contains a personal path")
	}
}
