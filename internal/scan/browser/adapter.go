package browser

import (
	"os"
	"path/filepath"

	"arch-clear/internal/plan"
)

// Known browser cache directory names and their parent app identifiers.
// Only cache folders, never profiles.
var knownBrowserCaches = map[string]struct{}{
	"chromium":      {},
	"google-chrome": {},
	"google-chrome-beta": {
	},
	"google-chrome-dev": {
	},
	"opera":       {},
	"opera-beta":  {},
	"firefox":     {},
	"brave":       {},
}

// ScanBrowserCaches scans known browser cache directories under the user's
// cache home for reclaimable space. It never touches profile directories.
func ScanBrowserCaches(rootPath string) (*plan.Plan, error) {
	absRoot, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}

	var items []plan.Item

	// Walk each known browser cache directory
	for browserDir := range knownBrowserCaches {
		// Check common locations
		locations := []string{
			filepath.Join(absRoot, ".cache", browserDir+" Cache"),
			filepath.Join(absRoot, ".cache", browserDir),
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
					Reason: "browser cache",
				})
			}
		}
	}

	if len(items) == 0 {
		return &plan.Plan{
			
			TotalSize: 0,
			
		}, nil
	}

	// Sort items by size descending for consistent ordering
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