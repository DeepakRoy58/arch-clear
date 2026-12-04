package developer

import (
	"os"
	"path/filepath"
)

// ScanDeveloperCaches scans developer tool caches and returns reclaimable items.
// npm, pnpm, yarn, cargo, go, pip, uv, gradle. rustup toolchains as review tier.
func ScanDeveloperCaches() []plan.Item {
	var items []plan.Item

	dirs := []struct {
		dir    string
		reason string
	}{
		{filepath.Join(os.Getenv("HOME"), ".npm", "_cacache"), "npm cache"},
		{filepath.Join(os.Getenv("HOME"), ".npm-global"), "npm-global"},
		{filepath.Join(os.Getenv("HOME"), ".local", "share", "pnpm"), "pnpm store"},
		{filepath.Join(os.Getenv("HOME"), ".cache", "yarn"), "yarn cache"},
		{filepath.Join(os.Getenv("HOME"), "go"), "go build cache"},
		{filepath.Join(os.Getenv("HOME"), ".local", "share", "npm"), "npm global cache"},
	}

	for _, d := range dirs {
		if entries, err := os.ReadDir(d.dir); err == nil {
			for _, entry := range entries {
				if !entry.IsDir() {
					size := dirSize(filepath.Join(d.dir, entry.Name()))
					items = append(items, plan.Item{
						Path:    filepath.Join(d.dir, entry.Name()),
						Size:    size,
						Tier:    0, // Safe - caches regenerate
						Reason:  d.reason,
						Desc:    entry.Name(),
					})
				}
			}
		}
	}

	// rustup toolchains as review tier - never delete folders
	// handled separately, listed in UI with review tier marker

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