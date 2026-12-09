package pkgs

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o600); err != nil {
		t.Fatal(err)
	}
}

func find(rows []Leftover, path string) *Leftover {
	for index := range rows {
		if rows[index].Path == path {
			return &rows[index]
		}
	}
	return nil
}

func hasLabel(rows []Leftover, label string) bool {
	for _, row := range rows {
		if row.Label == label {
			return true
		}
	}
	return false
}

func TestDiscoverPacmanApp(t *testing.T) {
	home := t.TempDir()
	write(t, filepath.Join(home, ".config", "MyEditor", "settings.json"), 100)
	write(t, filepath.Join(home, ".cache", "my-editor", "Cache", "blob"), 50)
	write(t, filepath.Join(home, ".ssh", "myeditor"), 10)

	identity := Identity{
		ID: "editor", Name: "MyEditor", Package: "my-editor", ExecBase: "myeditor",
		DesktopFile: "/usr/share/applications/myeditor.desktop", Source: "pacman",
	}
	rows, err := Discover(home, identity)
	if err != nil {
		t.Fatal(err)
	}
	application := find(rows, "pacman package my-editor")
	if application == nil || application.Label != "application" || application.Tier != "proven" || !application.Default {
		t.Fatalf("application row = %+v", application)
	}
	config := find(rows, filepath.Join(home, ".config", "MyEditor", "settings.json"))
	if config == nil || config.Label != ClassSettings || config.Size != 100 || config.Tier != "risk" || config.Default {
		t.Fatalf("config row = %+v", config)
	}
	if find(rows, filepath.Join(home, ".config", "MyEditor")) != nil {
		t.Fatal("the whole app config folder was offered as one row")
	}
	cache := find(rows, filepath.Join(home, ".cache", "my-editor"))
	if cache == nil || !IsCacheLabel(cache.Label) || cache.Size != 50 || !cache.Default {
		t.Fatalf("cache row = %+v", cache)
	}
	if find(rows, filepath.Join(home, ".ssh", "myeditor")) != nil {
		t.Fatal("a .ssh path was offered")
	}
	for _, row := range rows {
		if row.Path == filepath.Join(home, ".config") {
			t.Fatal("the whole .config was offered")
		}
	}
}

func TestDiscoverNeverFollowsSymlinks(t *testing.T) {
	home := t.TempDir()
	outside := t.TempDir()
	write(t, filepath.Join(outside, "secret"), 10)
	if err := os.MkdirAll(filepath.Join(home, ".cache"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(home, ".cache", "linked")); err != nil {
		t.Fatal(err)
	}
	rows, err := Discover(home, Identity{Name: "Linked", Package: "linked"})
	if err != nil {
		t.Fatal(err)
	}
	if find(rows, filepath.Join(home, ".cache", "linked")) != nil {
		t.Fatal("a symlink was offered")
	}
}

func TestDiscoverFlatpakApp(t *testing.T) {
	home := t.TempDir()
	desktop := filepath.Join(home, ".local/share/applications/org.example.App.desktop")
	write(t, desktop, 20)
	write(t, filepath.Join(home, ".var/app/org.example.App/config/x"), 30)

	rows, err := Discover(home, Identity{
		ID: "flatpak", Name: "Example", Source: "flatpak", FlatpakID: "org.example.App", DesktopFile: desktop,
	})
	if err != nil {
		t.Fatal(err)
	}
	application := find(rows, "flatpak org.example.App")
	if application == nil || application.Kind != "flatpak" || !application.Default {
		t.Fatalf("flatpak application row = %+v", application)
	}
	if data := find(rows, filepath.Join(home, ".var/app/org.example.App")); data == nil || data.Label != "app data" || data.Size != 30 {
		t.Fatalf("flatpak data row = %+v", data)
	}
	if entry := find(rows, desktop); entry == nil || entry.Label != "desktop entry" {
		t.Fatalf("desktop entry row = %+v", entry)
	}
}

func TestDiscoverAppImageAndWebapp(t *testing.T) {
	home := t.TempDir()
	appimage := filepath.Join(home, "Applications", "MyApp.AppImage")
	write(t, appimage, 128)
	webappDesktop := filepath.Join(home, ".local/share/applications/webapp.desktop")
	write(t, webappDesktop, 12)
	write(t, filepath.Join(home, ".config", "webapp"), 0)

	appimageRows, err := Discover(home, Identity{Name: "MyApp", ExecBase: "MyApp", DesktopFile: webappDesktop})
	if err != nil {
		t.Fatal(err)
	}
	if hasLabel(appimageRows, "application") {
		t.Fatal("an appimage without a package got a pacman application row")
	}
	webappRows, err := Discover(home, Identity{Name: "Webapp", DesktopFile: webappDesktop})
	if err != nil {
		t.Fatal(err)
	}
	if entry := find(webappRows, webappDesktop); entry == nil || entry.Label != "desktop entry" || entry.Tier != "proven" {
		t.Fatalf("webapp desktop row = %+v", entry)
	}
	empty := find(webappRows, filepath.Join(home, ".config", "webapp"))
	if empty == nil || !empty.Empty {
		t.Fatalf("empty folder row = %+v", empty)
	}
}

func TestDiscoverSpeculativeIsNeverTicked(t *testing.T) {
	home := t.TempDir()
	write(t, filepath.Join(home, ".config", "myeditor-backup", "x"), 5)
	rows, err := Discover(home, Identity{Name: "MyEditor"})
	if err != nil {
		t.Fatal(err)
	}
	row := find(rows, filepath.Join(home, ".config", "myeditor-backup"))
	if row == nil || row.Tier != "speculative" || row.Default {
		t.Fatalf("speculative row = %+v", row)
	}
}

func TestDiscoverSplitsElectronAppData(t *testing.T) {
	home := t.TempDir()
	code := filepath.Join(home, ".config", "Code")
	for name, size := range map[string]int{
		"Cache": 10, "CachedData": 20, "Code Cache": 30, "GPUCache": 40, "Crashpad": 5,
		"logs": 6, "blob_storage": 7, "workspaceStorage": 50, "History": 8,
		"User": 9, "Cookies": 11, "Local Storage": 12,
	} {
		write(t, filepath.Join(code, name, "x"), size)
	}
	write(t, filepath.Join(home, ".vscode", "extensions", "a", "f"), 13)

	rows, err := Discover(home, Identity{
		Name: "Code", Package: "code", ExecBase: "code",
		DesktopFile: "/usr/share/applications/code.desktop", Source: "pacman",
	})
	if err != nil {
		t.Fatal(err)
	}
	if find(rows, code) != nil {
		t.Fatal("the whole ~/.config/Code folder was offered as one row")
	}
	cases := []struct {
		name  string
		label string
		tier  string
		tick  bool
	}{
		{"Cache", "electron cache", "safe", true},
		{"Code Cache", "electron cache", "safe", true},
		{"blob_storage", "electron cache", "safe", true},
		{"logs", "logs", "safe", true},
		{"workspaceStorage", ClassWorkspace, "review", false},
		{"History", ClassWorkspace, "review", false},
		{"User", ClassSettings, "risk", false},
		{"Cookies", ClassSignIn, "risk", false},
		{"Local Storage", ClassSignIn, "risk", false},
	}
	for _, test := range cases {
		row := find(rows, filepath.Join(code, test.name))
		if row == nil {
			t.Fatalf("missing row for %s", test.name)
		}
		if row.Label != test.label || row.Tier != test.tier || row.Default != test.tick {
			t.Fatalf("%s = %+v, want %s/%s/tick %t", test.name, row, test.label, test.tier, test.tick)
		}
	}
	extensions := find(rows, filepath.Join(home, ".vscode", "extensions"))
	if extensions == nil || extensions.Label != ClassSettings || extensions.Default {
		t.Fatalf("extensions row = %+v", extensions)
	}
	user := find(rows, filepath.Join(code, "User"))
	if user.Size != 9 {
		t.Fatalf("user settings size = %d, want 9", user.Size)
	}
}
