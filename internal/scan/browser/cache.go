package browser

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"arch-clear/internal/plan"
	"arch-clear/internal/scan"
)

var cacheDirectoryNames = map[string]struct{}{
	"Cache":         {},
	"Code Cache":    {},
	"GPUCache":      {},
	"GrShaderCache": {},
	"ShaderCache":   {},
	"cache2":        {},
}

// ScanBrowserCaches scans known browser cache directories, never browser profiles.
func ScanBrowserCaches() ([]plan.Item, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, errors.New("home directory is unavailable")
	}
	roots := []struct {
		path   string
		reason string
	}{
		{filepath.Join(home, ".cache", "chromium"), "chromium cache"},
		{filepath.Join(home, ".cache", "BraveSoftware", "Brave-Browser"), "brave cache"},
		{filepath.Join(home, ".cache", "mozilla", "firefox"), "firefox cache"},
	}

	var items []plan.Item
	for _, root := range roots {
		cacheDirs, err := findCacheDirectories(root.path)
		if err != nil {
			return nil, fmt.Errorf("find %s directories: %w", root.reason, err)
		}
		for _, cacheDir := range cacheDirs {
			cacheItems, err := scan.ItemsAt(cacheDir, root.reason, 0)
			if err != nil {
				return nil, fmt.Errorf("scan %s: %w", root.reason, err)
			}
			items = append(items, cacheItems...)
		}
	}
	return items, nil
}

func findCacheDirectories(root string) ([]string, error) {
	info, err := os.Lstat(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect browser cache root: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, errors.New("browser cache root is not a real directory")
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("resolve browser cache root: %w", err)
	}
	if resolved != filepath.Clean(root) {
		return nil, errors.New("browser cache root contains a symlink")
	}

	var directories []string
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&os.ModeSymlink != 0 || !entry.IsDir() {
			return nil
		}
		if _, isCache := cacheDirectoryNames[entry.Name()]; isCache {
			directories = append(directories, path)
			return fs.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk browser cache root: %w", err)
	}
	return directories, nil
}
