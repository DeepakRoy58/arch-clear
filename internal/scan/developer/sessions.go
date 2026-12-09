package developer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"arch-clear/internal/plan"
)

type sessionRoot struct {
	path       string
	extensions []string
}

func sessionRoots(home string) []sessionRoot {
	return []sessionRoot{
		{path: filepath.Join(home, ".claude", "projects"), extensions: []string{".jsonl"}},
		{path: filepath.Join(home, ".codex", "sessions"), extensions: []string{".jsonl"}},
		{path: filepath.Join(home, ".cursor", "chats"), extensions: []string{".json", ".jsonl", ".db"}},
	}
}

// ScanAISessions finds ai tool session files older than maxAgeDays.
func ScanAISessions(maxAgeDays int) ([]plan.Item, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, errors.New("home directory is unavailable")
	}
	return scanAISessions(home, maxAgeDays, time.Now())
}

func scanAISessions(home string, maxAgeDays int, now time.Time) ([]plan.Item, error) {
	if maxAgeDays < 1 {
		maxAgeDays = 1
	}
	cutoff := now.Add(-time.Duration(maxAgeDays) * 24 * time.Hour)
	var items []plan.Item
	for _, root := range sessionRoots(home) {
		err := filepath.WalkDir(root.path, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				if os.IsNotExist(walkErr) && path == root.path {
					return filepath.SkipDir
				}
				return walkErr
			}
			if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				return nil
			}
			if !hasExtension(entry.Name(), root.extensions) {
				return nil
			}
			info, err := entry.Info()
			if err != nil || info.Size() == 0 || info.ModTime().After(cutoff) {
				return nil
			}
			items = append(items, plan.Item{
				Path:        path,
				Size:        info.Size(),
				Tier:        1,
				Reason:      fmt.Sprintf("review ai session older than %d days", maxAgeDays),
				Description: "ai tool session",
			})
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("scan ai sessions: %w", err)
		}
	}
	return items, nil
}

func hasExtension(name string, extensions []string) bool {
	for _, extension := range extensions {
		if strings.HasSuffix(name, extension) {
			return true
		}
	}
	return false
}
