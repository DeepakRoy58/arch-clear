package developer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"arch-clear/internal/plan"
	"arch-clear/internal/scan"
)

type cacheRoot struct {
	path   string
	reason string
	tier   int
}

// ScanDeveloperCaches scans explicit tool cache roots and excludes workspaces and installed data.
func ScanDeveloperCaches() ([]plan.Item, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, errors.New("home directory is unavailable")
	}
	return scanDeveloperCaches(home)
}

func scanDeveloperCaches(home string) ([]plan.Item, error) {
	roots := []cacheRoot{
		{filepath.Join(home, ".npm", "_cacache"), "npm download cache", 0},
		{filepath.Join(home, ".cache", "yarn"), "yarn cache", 0},
		{filepath.Join(home, ".cache", "pip"), "pip cache", 0},
		{filepath.Join(home, ".cache", "uv"), "uv cache", 0},
		{filepath.Join(home, ".cache", "go-build"), "go build cache", 0},
		{filepath.Join(home, ".cargo", "registry", "cache"), "cargo registry cache", 1},
		{filepath.Join(home, ".gradle", "caches"), "gradle cache", 1},
	}

	var items []plan.Item
	for _, root := range roots {
		cacheItems, err := scan.ItemsAt(root.path, root.reason, root.tier)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("scan %s: %w", root.reason, err)
		}
		items = append(items, cacheItems...)
	}
	return items, nil
}
