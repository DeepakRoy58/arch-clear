package browser

import (
	"os"
	"path/filepath"
	"arch-clear/internal/plan"
)

// ScanBrowserCaches scans browser cache directories and returns reclaimable items.
// Only cache folders, never profiles. Checks chromium family, firefox, brave.
func ScanBrowserCaches() []plan.Item {
	var items []plan.Item

	browsers := []struct {
		name string
		dir  string
	}{
		{"chromium", filepath.Join(os.Getenv("HOME"), ".cache", "chromium")},
		{"firefox", filepath.Join(os.Getenv("HOME"), ".mozilla", "firefox")},
		{"brave", filepath.Join(os.Getenv("HOME"), ".cache", "brave-browser")},
	}

	for _, b := range browsers {
		if entries, err := os.ReadDir(b.dir); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					size := dirSize(filepath.Join(b.dir, entry.Name()))
					items = append(items, plan.Item{
						Path:    filepath.Join(b.dir, entry.Name()),
						Size:    size,
						Tier:    0, // Safe - caches regenerate
						Reason:  "browser cache directory",
						Description:    b.name + " cache directory: " + entry.Name(),
					})
				}
			}
		}
	}

	return items
}

// dirSize returns the total size of a directory.
func dirSize(path string) int64 {
	var s int64
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0
	}
	for _, entry := range entries {
		if entry.IsDir() {
			s += dirSize(filepath.Join(path, entry.Name()))
		}
	}
	return s
}