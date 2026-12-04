package scan

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"

	"arch-clear/internal/plan"
)

var errSizeOverflow = errors.New("directory size exceeds int64")

// DirectorySize sums regular files without following symlinks.
func DirectorySize(root string) (int64, error) {
	if err := validateDirectoryRoot(root); err != nil {
		return 0, err
	}

	var total int64
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		size := info.Size()
		if size > math.MaxInt64-total {
			return errSizeOverflow
		}
		total += size
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("walk cache directory: %w", err)
	}
	return total, nil
}

// ItemsAt returns immediate regular files and directories below a cache root.
func ItemsAt(root, reason string, tier int) ([]plan.Item, error) {
	if err := validateDirectoryRoot(root); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read cache directory: %w", err)
	}
	items := make([]plan.Item, 0, len(entries))
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		info, err := os.Lstat(path)
		if err != nil {
			return nil, fmt.Errorf("inspect cache entry: %w", err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			continue
		}

		var size int64
		switch {
		case info.IsDir():
			size, err = DirectorySize(path)
		case info.Mode().IsRegular():
			size = info.Size()
		default:
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("measure cache entry: %w", err)
		}
		if size == 0 {
			continue
		}
		items = append(items, plan.Item{
			Path:        path,
			Size:        size,
			Tier:        tier,
			Reason:      reason,
			Description: reason,
		})
	}
	return items, nil
}

func validateDirectoryRoot(root string) error {
	if root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return errors.New("cache root must be a clean absolute path")
	}
	info, err := os.Lstat(root)
	if err != nil {
		return fmt.Errorf("inspect cache root: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return errors.New("cache root is not a real directory")
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("resolve cache root: %w", err)
	}
	if resolved != root {
		return errors.New("cache root contains a symlink")
	}
	return nil
}
