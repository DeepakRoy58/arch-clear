package pacman

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"arch-clear/internal/plan"
)

const cacheRoot = "/var/cache/pacman/pkg"

// ScanCache finds package archives without deleting or changing them.
func ScanCache() ([]plan.Item, error) {
	return scanCacheAt(cacheRoot)
}

func scanCacheAt(root string) ([]plan.Item, error) {
	if !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return nil, errors.New("package cache root must be a clean absolute path")
	}
	info, err := os.Lstat(root)
	if err != nil {
		return nil, fmt.Errorf("inspect package cache root: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, errors.New("package cache root is not a real directory")
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("resolve package cache root: %w", err)
	}
	if resolved != root {
		return nil, errors.New("package cache root contains a symlink")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read package cache: %w", err)
	}

	items := make([]plan.Item, 0, len(entries))
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		info, err := os.Lstat(path)
		if err != nil {
			return nil, fmt.Errorf("inspect package cache entry: %w", err)
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || !isPackageArchive(entry.Name()) {
			continue
		}
		if info.Size() == 0 {
			continue
		}
		items = append(items, plan.Item{
			Path:        path,
			Size:        info.Size(),
			Tier:        1,
			Reason:      "review package cache archive",
			Description: "package cache archive",
		})
	}
	return items, nil
}

func isPackageArchive(name string) bool {
	if strings.HasSuffix(name, ".part") {
		name = strings.TrimSuffix(name, ".part")
	}
	return strings.HasSuffix(name, ".pkg.tar.zst") ||
		strings.HasSuffix(name, ".pkg.tar.xz") ||
		strings.HasSuffix(name, ".pkg.tar.gz")
}
