package developer

import (
	"os"
	"path/filepath"

	"arch-clear/internal/plan"
)

// Known developer cache directory names and their associated build tools.
// Only caches, never auth files or settings.
var knownDeveloperCaches = map[string]struct{}{
	"cargo":     {},
	"cargo-lock": {},
	"npm":       {},
	"pnpm":      {},
	"yarn":      {},
	"pip":       {},
	"uv":        {},
	"gradle":    {},
	"go":        {},
	"rustup":    {},
}

// ScanDeveloperCaches scans known developer cache directories under the user's
// home for reclaimable space. It only looks at cache folders and never at
// settings, auth files, or installed toolchains.
func ScanDeveloperCaches(rootPath string) (*plan.Plan, error) {
	absRoot, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}

	var items []plan.Item

	// Walk each known developer cache directory
	for cacheDir := range knownDeveloperCaches {
		// Check common locations under home
		locations := []string{
			filepath.Join(absRoot, ".cache", cacheDir),
			filepath.Join(absRoot, ".local", "share", cacheDir),
		}

		for _, loc := range locations {
			info, err := os.Stat(loc)
			if err != nil || !info.IsDir() {
				continue
			}

			// Aggregate size of all files in this cache directory
			var total int64
			filepath.Walk(loc, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return nil
				}
				if !info.IsDir() {
					total += info.Size()
				}
				return nil
			})

			if total > 0 {
				items = append(items, plan.Item{
					Path:   loc,
					Size:   total,
					Tier:   plan.TierReview,
					Reason: "developer cache",
				})
			}
		}
	}

	if len(items) == 0 {
		return &plan.Plan{
			
			TotalSize: 0,
			
		}, nil
	}

	// Sort items by size descending
	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].Size > items[i].Size {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	return &plan.Plan{


		TotalSize: totalItemSizes(items),
	}, nil
}

func totalItemSizes(items []plan.Item) int64 {
	var s int64
	for _, item := range items {
		s += item.Size
	}
	return s
}

func countItems(items []plan.Item) int {
	count := 0
	for range items {
		count++
	}
	return count
}