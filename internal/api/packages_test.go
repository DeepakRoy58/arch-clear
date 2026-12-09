package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"arch-clear/internal/hostdata"
	"arch-clear/internal/run"
)

func withPackageFixture(t *testing.T, packages []hostdata.Package) {
	t.Helper()
	withFlatpakFixture(t, nil)
	previous := installedPackages
	installedPackages = func() ([]hostdata.Package, error) { return packages, nil }
	t.Cleanup(func() { installedPackages = previous })
}

func withFlatpakFixture(t *testing.T, ids []string) {
	t.Helper()
	previous := installedFlatpaks
	installedFlatpaks = func() ([]string, error) { return ids, nil }
	t.Cleanup(func() { installedFlatpaks = previous })
}

func TestPreviewPackageRemovalRejectsUnsafeSelections(t *testing.T) {
	withPackageFixture(t, []hostdata.Package{
		{Name: "linux", Size: 1},
		{Name: "firefox", Size: 10},
	})
	service := NewService(nil)

	for _, names := range [][]string{
		{},
		{"linux"},
		{"missing"},
		{"-rf"},
		{"firefox", "firefox"},
		{"../firefox"},
	} {
		if _, err := service.PreviewPackageRemoval(names); err == nil {
			t.Fatalf("PreviewPackageRemoval(%v) accepted an unsafe selection", names)
		}
	}
}

func TestExecutePackageRemovalRunsPkexec(t *testing.T) {
	withPackageFixture(t, []hostdata.Package{
		{Name: "firefox", Size: 10},
		{Name: "editor", Size: 20},
	})
	previousLookPath := lookPath
	lookPath = func(string) (string, error) { return "/usr/bin/pkexec", nil }
	t.Cleanup(func() { lookPath = previousLookPath })

	var gotName string
	var gotArgs []string
	previousRun := runCommand
	runCommand = func(_ context.Context, name string, args ...string) ([]byte, error) {
		gotName = name
		gotArgs = append([]string(nil), args...)
		return []byte("ok"), nil
	}
	t.Cleanup(func() { runCommand = previousRun })
	t.Setenv("ARCH_CLEAR_DEMO", "0")

	service := NewService(nil)
	preview, err := service.PreviewPackageRemoval([]string{"firefox", "editor"})
	if err != nil {
		t.Fatalf("PreviewPackageRemoval: %v", err)
	}
	if preview.TotalSize != 30 || len(preview.Packages) != 2 {
		t.Fatalf("preview = %+v", preview)
	}
	if preview.Packages[0].Name != "editor" || preview.Packages[1].Name != "firefox" {
		t.Fatalf("preview packages must be sorted: %+v", preview.Packages)
	}

	result, err := service.ExecutePackageRemoval([]string{"firefox", "editor"}, preview.PlanHash)
	if err != nil {
		t.Fatalf("ExecutePackageRemoval: %v", err)
	}
	if !result.Finished || len(result.Steps) != 2 {
		t.Fatalf("result = %+v", result)
	}
	if gotName != "pkexec" {
		t.Fatalf("command = %q, want pkexec", gotName)
	}
	want := []string{"pacman", "-R", "--noconfirm", "--", "editor", "firefox"}
	if strings.Join(gotArgs, " ") != strings.Join(want, " ") {
		t.Fatalf("args = %v, want %v", gotArgs, want)
	}
	for _, argument := range gotArgs {
		if argument == "-Rns" || argument == "-Rs" || argument == "-Rn" || argument == "-n" || argument == "-s" {
			t.Fatalf("removal must not delete configs or cascade dependencies: %v", gotArgs)
		}
	}
}

func TestExecutePackageRemovalRejectsChangedHash(t *testing.T) {
	withPackageFixture(t, []hostdata.Package{{Name: "firefox", Size: 10}})
	service := NewService(nil)
	if _, err := service.ExecutePackageRemoval([]string{"firefox"}, "stale"); err == nil {
		t.Fatal("ExecutePackageRemoval accepted a stale hash")
	}
}

func TestExecutePackageRemovalSkipsInDemoMode(t *testing.T) {
	withPackageFixture(t, []hostdata.Package{{Name: "firefox", Size: 10}})
	called := false
	previousRun := runCommand
	runCommand = func(context.Context, string, ...string) ([]byte, error) {
		called = true
		return nil, errors.New("must not run")
	}
	t.Cleanup(func() { runCommand = previousRun })
	t.Setenv("ARCH_CLEAR_DEMO", "1")

	service := NewService(nil)
	preview, err := service.PreviewPackageRemoval([]string{"firefox"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.ExecutePackageRemoval([]string{"firefox"}, preview.PlanHash)
	if err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("demo mode ran pkexec")
	}
	if len(result.Steps) != 1 || result.Steps[0].Status != "skipped" {
		t.Fatalf("demo steps = %+v", result.Steps)
	}
}

func TestExecutePackageRemovalUninstallsFlatpak(t *testing.T) {
	withPackageFixture(t, nil)
	withFlatpakFixture(t, []string{"org.example.App"})
	previousLookPath := lookPath
	lookPath = func(string) (string, error) { return "/usr/bin/flatpak", nil }
	t.Cleanup(func() { lookPath = previousLookPath })

	var calls [][]string
	previousRun := runCommand
	runCommand = func(_ context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, append([]string{name}, args...))
		return []byte("ok"), nil
	}
	t.Cleanup(func() { runCommand = previousRun })
	t.Setenv("ARCH_CLEAR_DEMO", "0")

	service := NewService(nil)
	preview, err := service.PreviewPackageRemoval([]string{"org.example.App"})
	if err != nil {
		t.Fatalf("PreviewPackageRemoval: %v", err)
	}
	if len(preview.Packages) != 1 || preview.Packages[0].Kind != "flatpak" {
		t.Fatalf("preview = %+v", preview)
	}
	result, err := service.ExecutePackageRemoval([]string{"org.example.App"}, preview.PlanHash)
	if err != nil {
		t.Fatalf("ExecutePackageRemoval: %v", err)
	}
	if !result.Finished || len(result.Steps) != 1 {
		t.Fatalf("result = %+v", result)
	}
	if len(calls) != 1 || calls[0][0] != "flatpak" || calls[0][1] != "uninstall" || calls[0][4] != "org.example.App" {
		t.Fatalf("flatpak calls = %v", calls)
	}
}

func TestPackageFilesCountsOwnedFiles(t *testing.T) {
	previous := runCommand
	runCommand = func(_ context.Context, name string, args ...string) ([]byte, error) {
		if name != "pacman" || args[0] != "-Ql" || args[1] != "firefox" {
			t.Fatalf("unexpected command %s %v", name, args)
		}
		return []byte("firefox /usr/lib/firefox/firefox\nfirefox /usr/share/applications/firefox.desktop\n"), nil
	}
	t.Cleanup(func() { runCommand = previous })
	count, err := NewService(nil).PackageFiles("firefox")
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
	if _, err := NewService(nil).PackageFiles("-rf"); err == nil {
		t.Fatal("a flag like name must be refused")
	}
}

func TestWhyChainWalksToAnExplicitPackage(t *testing.T) {
	packages := []hostdata.Package{
		{Name: "a52dec", InstallReason: "dependency", RequiredBy: []string{"ffmpeg"}},
		{Name: "ffmpeg", InstallReason: "dependency", RequiredBy: []string{"mpv"}},
		{Name: "mpv", InstallReason: "explicit", RequiredBy: []string{}},
		{Name: "orphan", InstallReason: "dependency", RequiredBy: []string{}},
		{Name: "loop-a", InstallReason: "dependency", RequiredBy: []string{"loop-b"}},
		{Name: "loop-b", InstallReason: "dependency", RequiredBy: []string{"loop-a"}},
	}
	chain, note := WhyChain("a52dec", packages)
	if note != "" || len(chain) != 3 || chain[0] != "a52dec" || chain[1] != "ffmpeg" || chain[2] != "mpv" {
		t.Fatalf("chain = %v %q", chain, note)
	}
	if _, note := WhyChain("mpv", packages); note != "installed by you" {
		t.Fatalf("explicit note = %q", note)
	}
	if _, note := WhyChain("orphan", packages); note != "nothing needs it" {
		t.Fatalf("orphan note = %q", note)
	}
	if chain, _ := WhyChain("loop-a", packages); len(chain) != 1 {
		t.Fatalf("a cycle must not loop: %v", chain)
	}
}

func TestMarkPackageSendsTheHelperPlan(t *testing.T) {
	withPackageFixture(t, []hostdata.Package{{Name: "ffmpeg", Size: 10}})
	previous := runHelper
	var got run.HelperPlan
	runHelper = func(payload []byte) error {
		return json.Unmarshal(payload, &got)
	}
	t.Cleanup(func() { runHelper = previous })
	previousLook := lookPath
	lookPath = func(string) (string, error) { return "/usr/bin/pkexec", nil }
	t.Cleanup(func() { lookPath = previousLook })
	t.Setenv("ARCH_CLEAR_DEMO", "0")

	if err := NewService(nil).MarkPackage("ffmpeg", true); err != nil {
		t.Fatalf("MarkPackage: %v", err)
	}
	if got.Operation != "mark" || len(got.Names) != 1 || got.Names[0] != "ffmpeg" || !got.AsDeps {
		t.Fatalf("helper plan = %+v", got)
	}
}

func TestMarkPackageRefusesCriticalAndUnknown(t *testing.T) {
	withPackageFixture(t, []hostdata.Package{{Name: "ffmpeg", Size: 10}})
	called := false
	previous := runHelper
	runHelper = func([]byte) error {
		called = true
		return nil
	}
	t.Cleanup(func() { runHelper = previous })
	t.Setenv("ARCH_CLEAR_DEMO", "0")

	service := NewService(nil)
	if err := service.MarkPackage("linux", true); err == nil {
		t.Fatal("a critical package was accepted")
	}
	if err := service.MarkPackage("missing", true); err == nil {
		t.Fatal("an unknown package was accepted")
	}
	if called {
		t.Fatal("the helper ran for a refused name")
	}
}
