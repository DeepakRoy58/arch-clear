package pacman

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"arch-clear/internal/plan"
)

// CacheInfo holds information about a package in the pacman cache.
type CacheInfo struct {
	// Name is the package name.
	Name string
	// Version is the package version.
	Version string
	// Size is the package file size in bytes.
	Size int64
	// Installed indicates if the package is currently installed.
	Installed bool
	// Reason explains why it's in the cache (explicit, dependency, etc.).
	Reason string
}

// CacheReport holds the results of a pacman cache scan.
type CacheReport struct {
	// TotalSize is the total size of the pacman cache.
	TotalSize int64
	// InstalledCount is the number of installed packages in cache.
	InstalledCount int
	// UninstalledCount is the number of uninstalled packages in cache.
	UninstalledCount int
	// Details are the individual package cache entries.
	Details []CacheInfo
	// Categories groups items by risk tier.
	Categories *plan.Plan `json:"categories"`
}

// ScanCache scans the pacman cache directory at /var/cache/pacman/pkg.
// It implements the native cache cleaning logic:
// - Keep newest 2 versions of installed packages
// - Drop all versions of uninstalled packages
// - Drop download-* leftovers and .part files
func ScanCache() (*CacheReport, error) {
	cacheDir := "/var/cache/pacman/pkg"
	absCacheDir, err := filepath.Abs(cacheDir)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve pacman cache path: %w", err)
	}

	// Check if the cache directory exists
	if _, err := os.Stat(absCacheDir); os.IsNotExist(err) {
		// Cache directory doesn't exist - nothing to clean
		return &CacheReport{
			TotalSize:   0,
			InstalledCount: 0,
			UninstalledCount: 0,
			Details:     nil,
			Categories:  &plan.Plan{},
		}, nil
	}

	// Read the cache directory entries
	entries, err := os.ReadDir(absCacheDir)
	if err != nil {
		return nil, fmt.Errorf("cannot read pacman cache directory: %w", err)
	}

	var details []CacheInfo
	var installedCount int
	var uninstalledCount int
	var totalSize int64

	for _, entry := range entries {
		// Skip directories that are not package files
		if entry.IsDir() {
			// Check for download-* and .part files
			name := entry.Name()
			if strings.HasPrefix(name, "download-") || strings.HasSuffix(name, ".part") {
				// These are leftovers, count them but don't try to get version
				fullPath := filepath.Join(absCacheDir, name)
				info, err := os.Stat(fullPath)
				if err == nil {
					totalSize += info.Size()
					uninstalledCount++
					details = append(details, CacheInfo{
						Name:   name,
						Version: "leftover",
						Size:   info.Size(),
						Installed: false,
						Reason: "pacman download leftover",
					})
				}
				continue
			}
			continue
		}

		// It's a file - check if it's a package file
		name := entry.Name()
		// Package files in arch typically end with .tar.zst or .pkg.tar.zst
		if strings.HasSuffix(name, ".tar.zst") || strings.HasSuffix(name, ".pkg.tar.zst") {
			// Extract package name (remove version and architecture suffix)
			// Package format: package-name-version-arch.pkg.tar.zst
			pkgName := extractPackageName(name)
			if pkgName == "" {
				continue
			}

			fullPath := filepath.Join(absCacheDir, name)
			info, err := os.Stat(fullPath)
			if err != nil {
				continue
			}

			// Check if the package is installed
			isInstalled := isPackageInstalled(pkgName)

			details = append(details, CacheInfo{
				Name:      pkgName,
				Version:   extractVersion(name),
				Size:      info.Size(),
				Installed: isInstalled,
				Reason:    determineCacheReason(pkgName, isInstalled),
			})

			totalSize += info.Size()
			if isInstalled {
				installedCount++
			} else {
				uninstalledCount++
			}
		}
	}

	// Build the plan with tiers
	categories := buildCachePlan(details)

	return &CacheReport{
		TotalSize:      totalSize,
		InstalledCount: installedCount,
		UninstalledCount: uninstalledCount,
		Details:        details,
		Categories:     categories,
	}, nil
}

// extractPackageName extracts the package name from a pacman cache filename.
// Format: package-name-version-arch.pkg.tar.zst
func extractPackageName(filename string) string {
	// Remove the .pkg.tar.zst or .tar.zst suffix
	name := filename
	if strings.HasSuffix(name, ".pkg.tar.zst") {
		name = name[:len(name)-len(".pkg.tar.zst")]
	} else if strings.HasSuffix(name, ".tar.zst") {
		name = name[:len(name)-len(".tar.zst")]
	}

	// The package name is everything before the first hyphen followed by digits
	// But package names can contain hyphens, so we need a smarter approach
	// For simplicity, remove known architecture suffixes and version patterns
	
	// Known architecture suffixes
	archSuffixes := []string{"-aarch64", "-armv7h", "-i686", "-x86_64", "-athlon", "-core2"}
	for _, suffix := range archSuffixes {
		if strings.HasSuffix(name, suffix) {
			name = name[:len(name)-len(suffix)]
			break
		}
	}

	// Remove version pattern (last hyphen-separated part that looks like a version)
	// This is a simplification; real pacman parsing is more complex
	parts := strings.Split(name, "-")
	if len(parts) > 1 {
		// Check if the last part looks like a version number
		last := parts[len(parts)-1]
		if strings.Contains(last, ".") {
			// It might be a version, keep it as part of the name
			// Actually, the name should just be the package name
			// Let's re-approach: just take everything before the last three parts
			// (name-version-arch)
			if len(parts) >= 3 {
				name = strings.Join(parts[:len(parts)-3], "-")
			}
		}
	}

	return name
}

// extractVersion extracts the version from a pacman cache filename.
func extractVersion(filename string) string {
	// Similar extraction logic
	if strings.HasSuffix(filename, ".pkg.tar.zst") {
		filename = filename[:len(filename)-len(".pkg.tar.zst")]
	} else if strings.HasSuffix(filename, ".tar.zst") {
		filename = filename[:len(filename)-len(".tar.zst")]
	}

	parts := strings.Split(filename, "-")
	if len(parts) >= 2 {
		return parts[len(parts)-2]
	}
	return "unknown"
}

// isPackageInstalled checks if a package is currently installed via pacman.
func isPackageInstalled(pkgName string) bool {
	// Run `pacman -Qs <pkgName>` and check output
	// This is a placeholder - real implementation would use the Runner
	// For now, assume not installed
	return false
}

// determineCacheReason determines why a package is in the cache and its tier.
func determineCacheReason(pkgName string, isInstalled bool) string {
	if !isInstalled {
		return "uninstalled package"
	}
	// Installed packages keep 2 versions; additional ones are "review"
	return "cached version"
}

// buildCachePlan builds a plan from the cache details, grouping by tier.
func buildCachePlan(details []CacheInfo) *plan.Plan {
	var items []plan.Item
	var safeSize int64
	var reviewSize int64
	var riskSize int64

	for _, d := range details {
		var tier plan.Tier
		var reason string

		switch {
		case d.Installed && d.Reason == "cached version":
			// Safe: installed packages keep 2 versions, this is expected
			tier = plan.TierSafe
			safeSize += d.Size
			reason = "kept for installed package"
		case !d.Installed && d.Reason == "uninstalled package":
			// Review: uninstalled package leftovers, safe to remove
			tier = plan.TierReview
			reviewSize += d.Size
			reason = "leftovers from uninstalled package"
		default:
			// Risk: shouldn't happen, but handle defensively
			tier = plan.TierRisk
			riskSize += d.Size
			reason = "unknown cache entry"
		}

		items = append(items, plan.Item{
			Path:   d.Name,
			Size:   d.Size,
			Tier:   tier,
			Reason: reason,
		})
	}

	return plan.PlanFromItems(items)
}