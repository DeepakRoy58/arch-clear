package run

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"arch-clear/internal/plan"
)

func TestDemoPlanExecutorDoesNotRemoveItems(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keep-me")
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}

	p := plan.PlanFromItems([]plan.Item{{Path: path, Size: 7, Tier: 0, Reason: "fixture"}})
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = writer
	var progress []Progress
	err = NewDemoPlanExecutor().ExecutePlanWithProgress(p, func(step Progress) {
		progress = append(progress, step)
	})
	closeErr := writer.Close()
	os.Stdout = stdout
	if err != nil {
		t.Fatalf("execute demo plan: %v", err)
	}
	if closeErr != nil {
		t.Fatalf("close captured output: %v", closeErr)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read demo output: %v", err)
	}
	if got, want := string(output), "skipped: demo mode, nothing is removed\n"; got != want {
		t.Fatalf("demo output = %q, want %q", got, want)
	}
	if strings.Contains(string(output), path) {
		t.Fatal("demo output exposed a filesystem path")
	}
	if len(progress) != 1 || progress[0].Status != "skipped" || progress[0].Message != "demo mode, nothing is removed" {
		t.Fatalf("demo progress = %+v, want one skipped step", progress)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("demo executor changed the fixture: %v", err)
	}
}

func TestPlanExecutorRemovesFixtureTree(t *testing.T) {
	root := t.TempDir()
	cacheFile := filepath.Join(root, ".cache", "app", "blob.bin")
	cacheDir := filepath.Join(root, ".cache", "old-tool")
	if err := os.MkdirAll(filepath.Dir(cacheFile), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cacheFile, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, "nested.txt"), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}

	items := []plan.Item{
		{Path: cacheFile, Size: 7, Tier: 0, Reason: "cache"},
		{Path: cacheDir, Size: 7, Tier: 0, Reason: "cache"},
	}
	p := plan.PlanFromItems(items)
	var progress []Progress
	executor := &PlanExecutor{Root: root}
	if err := executor.ExecutePlanWithProgress(p, func(step Progress) {
		progress = append(progress, step)
	}); err != nil {
		t.Fatalf("execute production plan: %v", err)
	}
	if len(progress) != 2 || progress[0].Status != "removed" || progress[1].Status != "removed" {
		t.Fatalf("progress = %+v, want two removed steps", progress)
	}
	for _, item := range items {
		if _, err := os.Stat(item.Path); !os.IsNotExist(err) {
			t.Fatalf("%s still exists after removal: %v", item.Path, err)
		}
	}
}

func TestPlanExecutorRefusesPathOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "keep-me")
	if err := os.WriteFile(outside, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	p := plan.PlanFromItems([]plan.Item{{Path: outside, Size: 7, Tier: 0, Reason: "fixture"}})
	var progress []Progress
	executor := &PlanExecutor{Root: root}
	if err := executor.ExecutePlanWithProgress(p, func(step Progress) {
		progress = append(progress, step)
	}); err != nil {
		t.Fatalf("execute production plan: %v", err)
	}
	if len(progress) != 1 || progress[0].Status != "failed" {
		t.Fatalf("progress = %+v, want one failed step", progress)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("executor changed a path outside its root: %v", err)
	}
}

func TestPlanExecutorRefusesSymlink(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, ".cache", "target")
	if err := os.MkdirAll(target, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, ".cache", "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	p := plan.PlanFromItems([]plan.Item{{Path: link, Size: 7, Tier: 0, Reason: "fixture"}})
	var progress []Progress
	executor := &PlanExecutor{Root: root}
	if err := executor.ExecutePlanWithProgress(p, func(step Progress) {
		progress = append(progress, step)
	}); err != nil {
		t.Fatalf("execute production plan: %v", err)
	}
	if len(progress) != 1 || progress[0].Status != "failed" {
		t.Fatalf("progress = %+v, want one failed step", progress)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("executor removed a symlink: %v", err)
	}
}

func TestHelperIsDisabledOnlyInDemoMode(t *testing.T) {
	t.Setenv("ARCH_CLEAR_DEMO", "1")
	if HelperEnabled() {
		t.Fatal("helper must be disabled in demo mode")
	}

	t.Setenv("ARCH_CLEAR_DEMO", "0")
	if !HelperEnabled() {
		t.Fatal("helper should be enabled outside demo mode")
	}
}

func TestPlanExecutorTrashesReviewItems(t *testing.T) {
	root := t.TempDir()
	review := filepath.Join(root, ".cache", "review-item")
	if err := os.MkdirAll(review, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(review, "blob"), []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := plan.PlanFromItems([]plan.Item{{Path: review, Size: 7, Tier: 1, Reason: "review"}})
	var progress []Progress
	executor := &PlanExecutor{Root: root, TrashReview: true}
	if err := executor.ExecutePlanWithProgress(p, func(step Progress) {
		progress = append(progress, step)
	}); err != nil {
		t.Fatal(err)
	}
	if len(progress) != 1 || progress[0].Status != "trashed" {
		t.Fatalf("progress = %+v, want one trashed step", progress)
	}
	if _, err := os.Stat(review); !os.IsNotExist(err) {
		t.Fatalf("review item still exists: %v", err)
	}
	trashed := filepath.Join(root, ".local/share/Trash/files/review-item/blob")
	if _, err := os.Stat(trashed); err != nil {
		t.Fatalf("trashed file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".local/share/Trash/info/review-item.trashinfo")); err != nil {
		t.Fatalf("trash info missing: %v", err)
	}
}

func TestPlanExecutorDeletesReviewItemsWhenConfigured(t *testing.T) {
	root := t.TempDir()
	review := filepath.Join(root, ".cache", "review-item")
	if err := os.MkdirAll(review, 0o700); err != nil {
		t.Fatal(err)
	}
	p := plan.PlanFromItems([]plan.Item{{Path: review, Size: 7, Tier: 1, Reason: "review"}})
	executor := &PlanExecutor{Root: root, TrashReview: false}
	if err := executor.ExecutePlan(p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(review); !os.IsNotExist(err) {
		t.Fatalf("review item still exists: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".local/share/Trash")); !os.IsNotExist(err) {
		t.Fatalf("delete mode wrote to the trash: %v", err)
	}
}

func TestHelperMarkRunsPacmanDashD(t *testing.T) {
	previous := helperRun
	var gotName string
	var gotArgs []string
	helperRun = func(name string, args ...string) ([]byte, error) {
		gotName = name
		gotArgs = append([]string(nil), args...)
		return nil, nil
	}
	t.Cleanup(func() { helperRun = previous })

	payload := []byte(`{"Operation":"mark","Names":["ffmpeg"],"AsDeps":true}`)
	if err := RemoveAsHelper(payload); err != nil {
		t.Fatalf("RemoveAsHelper: %v", err)
	}
	if gotName != "pacman" || strings.Join(gotArgs, " ") != "-D --asdeps ffmpeg" {
		t.Fatalf("command = %s %v, want pacman -D --asdeps ffmpeg", gotName, gotArgs)
	}

	if err := RemoveAsHelper([]byte(`{"Operation":"mark","Names":["mpv"],"AsDeps":false}`)); err != nil {
		t.Fatal(err)
	}
	if strings.Join(gotArgs, " ") != "-D --asexplicit mpv" {
		t.Fatalf("args = %v", gotArgs)
	}
}

func TestHelperMarkRefusesBadInput(t *testing.T) {
	called := false
	previous := helperRun
	helperRun = func(string, ...string) ([]byte, error) {
		called = true
		return nil, nil
	}
	t.Cleanup(func() { helperRun = previous })

	for _, payload := range []string{
		`not json`,
		`{"Operation":"mark","Names":[]}`,
		`{"Operation":"mark","Names":["-rf"]}`,
		`{"Operation":"mark","Names":["../x"]}`,
		`{"Operation":"mark","Names":["linux"]}`,
		`{"Operation":"shred","Names":["ffmpeg"]}`,
	} {
		if err := RemoveAsHelper([]byte(payload)); err == nil {
			t.Fatalf("payload %s was accepted", payload)
		}
	}
	if called {
		t.Fatal("the helper ran pacman for a refused payload")
	}
}
