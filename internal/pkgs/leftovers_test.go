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
	config := find(rows, filepath.Join(home, ".config", "MyEditor"))
	if config == nil || config.Label != "config" || config.Size != 100 || config.Tier != "probable" {
		t.Fatalf("config row = %+v", config)
	}
	cache := find(rows, filepath.Join(home, ".cache", "my-editor", "Cache"))
	if cache == nil || cache.Label != "cache" || cache.Size != 50 {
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
