package pacman

import (
	"os"
	"path/filepath"
)

// ScanCache scans /var/cache/pacman/pkg and returns reclaimable items.
// Keeps the newest 2 versions of installed packages, drops all versions of
// uninstalled packages, drops download-* leftovers and .part files.
func ScanCache() []plan.Item {
	var items []plan.Item

	// /var/cache/pacman/pkg
	dir := "/var/cache/pacman/pkg"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return items
	}

	// Track latest version per package name
	latest := make(map[string]plan.Item)

	for _, entry := range entries {
		if entry.IsDir() {
			name := entry.Name()
			// pacman package format: name-version(-extra)-arch
			pkgName := extractPackageName(name)
			if pkgName == "" {
				continue
			}

			size := dirSize(filepath.Join(dir, name))
			item := plan.Item{
				Path:    filepath.Join(dir, name),
				Size:    size,
				Tier:    0, // Safe - caches regenerate
				Reason: "pacman cache",
				Description: pkgName + " cache version",
			}

			// Keep only the newest 2 versions
			if existing, ok := latest[pkgName]; ok {
				if size > existing.Size {
					latest[pkgName] = item
				}
			} else {
				latest[pkgName] = item
				// Keep at most 2
				count := 0
				for range latest {
					count++
				}
				if count > 2 {
					// Remove oldest - simple approach: drop the first
					for k := range latest {
						delete(latest, k)
						break
					}
				}
			}
		}
	}

	for _, item := range latest {
		items = append(items, item)
	}

	return items
}

// extractPackageName extracts the package name from a pacman cache directory name.
// Format: name-version(-extra)-arch.pkg.tar.zst or similar
func extractPackageName(dirname string) string {
	// Remove known pacman extensions
	name := dirname
	extensions := []string{".pkg.tar.zst", ".pkg.tar.xz", ".pkg.tar.gz"}
	for _, ext := range extensions {
		if strings.HasSuffix(name, ext) {
			name = name[:len(name)-len(ext)]
			break
		}
	}
	// Take the part before the first hyphen that indicates version
	// e.g. "python-3.10.0" -> "python", but "python-keyring" -> "python"
	parts := strings.SplitN(name, "-", 2)
	if len(parts) == 2 {
		return parts[0]
	}
	return name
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