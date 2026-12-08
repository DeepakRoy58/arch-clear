package pacman

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"arch-clear/internal/plan"
)

const cacheRoot = "/var/cache/pacman/pkg"

// ScanCache finds package archives without deleting or changing them.
func ScanCache() ([]plan.Item, error) {
	return scanCacheAt(cacheRoot)
}

// ScanCacheKeep finds package archives while keeping the newest keep versions
// of every package, matching the settings dropdown.
func ScanCacheKeep(keep int) ([]plan.Item, error) {
	if keep < 1 {
		keep = 1
	}
	items, err := scanCacheAt(cacheRoot)
	if err != nil {
		return nil, err
	}
	return KeepNewest(items, keep), nil
}

// KeepNewest drops the newest keep archives of each package by version order.
func KeepNewest(items []plan.Item, keep int) []plan.Item {
	grouped := make(map[string][]plan.Item)
	for _, item := range items {
		grouped[archivePackage(item.Path)] = append(grouped[archivePackage(item.Path)], item)
	}
	kept := make([]plan.Item, 0, len(items))
	for _, group := range grouped {
		sort.Slice(group, func(i, j int) bool {
			return archiveVersion(group[i].Path) > archiveVersion(group[j].Path)
		})
		if len(group) <= keep {
			continue
		}
		kept = append(kept, group[keep:]...)
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].Path < kept[j].Path })
	return kept
}

func archiveParts(path string) []string {
	name := filepath.Base(path)
	name = strings.TrimSuffix(name, ".part")
	for _, suffix := range []string{".pkg.tar.zst", ".pkg.tar.xz", ".pkg.tar.gz"} {
		if strings.HasSuffix(name, suffix) {
			name = strings.TrimSuffix(name, suffix)
			break
		}
	}
	return strings.Split(name, "-")
}

func archivePackage(path string) string {
	parts := archiveParts(path)
	if len(parts) < 4 {
		return filepath.Base(path)
	}
	return strings.Join(parts[:len(parts)-3], "-")
}

func archiveVersion(path string) string {
	parts := archiveParts(path)
	if len(parts) < 4 {
		return ""
	}
	return strings.Join(parts[len(parts)-3:len(parts)-1], "-")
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
	name = strings.TrimSuffix(name, ".part")
	return strings.HasSuffix(name, ".pkg.tar.zst") ||
		strings.HasSuffix(name, ".pkg.tar.xz") ||
		strings.HasSuffix(name, ".pkg.tar.gz")
}
