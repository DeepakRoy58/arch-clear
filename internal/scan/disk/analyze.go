package disk

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"

	"golang.org/x/sys/unix"
)

const (
	maxEntries        = 250_000
	maxDisplayEntries = 20
)

var errEntryLimit = errors.New("disk scan entry limit reached")

// Entry is a home-folder entry and its measured logical size.
type Entry struct {
	Name  string
	Kind  string
	Size  int64
	Files uint64
}

// Report contains filesystem capacity and per-entry disk usage.
type Report struct {
	TotalBytes     int64
	UsedBytes      int64
	AvailableBytes int64
	Entries        []Entry
	TotalEntries   uint64
	ScannedEntries uint64
	SkippedMounts  uint64
	Partial        bool
	Truncated      bool
}

// Analyze measures immediate home-folder entries without following symlinks or nested mounts.
func Analyze(root string) (Report, error) {
	if root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return Report{}, errors.New("home directory must be a clean absolute path")
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return Report{}, fmt.Errorf("resolve home directory: %w", err)
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		return Report{}, fmt.Errorf("inspect home directory: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return Report{}, errors.New("home directory is not a real directory")
	}

	rootMount, err := mountID(resolved)
	if err != nil {
		return Report{}, fmt.Errorf("inspect home filesystem: %w", err)
	}
	var stats unix.Statfs_t
	if err := unix.Statfs(resolved, &stats); err != nil {
		return Report{}, fmt.Errorf("read home filesystem capacity: %w", err)
	}
	if stats.Bsize <= 0 || stats.Bfree > stats.Blocks || stats.Bavail > stats.Blocks {
		return Report{}, errors.New("home filesystem returned invalid capacity values")
	}
	total, err := multiplyBlocks(stats.Blocks, uint64(stats.Bsize))
	if err != nil {
		return Report{}, fmt.Errorf("home filesystem total size: %w", err)
	}
	usedBlocks := stats.Blocks - stats.Bfree
	used, err := multiplyBlocks(usedBlocks, uint64(stats.Bsize))
	if err != nil {
		return Report{}, fmt.Errorf("home filesystem used size: %w", err)
	}
	available, err := multiplyBlocks(stats.Bavail, uint64(stats.Bsize))
	if err != nil {
		return Report{}, fmt.Errorf("home filesystem available size: %w", err)
	}

	entries, err := os.ReadDir(resolved)
	if err != nil {
		return Report{}, fmt.Errorf("read home directory: %w", err)
	}
	report := Report{
		TotalBytes:     total,
		UsedBytes:      used,
		AvailableBytes: available,
		Entries:        make([]Entry, 0, len(entries)),
	}

	for _, entry := range entries {
		if report.ScannedEntries >= maxEntries {
			report.Partial = true
			break
		}
		path := filepath.Join(resolved, entry.Name())
		info, err := os.Lstat(path)
		if err != nil {
			return Report{}, fmt.Errorf("inspect home entry: %w", err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			report.ScannedEntries++
			continue
		}

		switch {
		case info.IsDir():
			entryMount, err := mountID(path)
			if err != nil {
				return Report{}, fmt.Errorf("inspect home entry filesystem: %w", err)
			}
			if entryMount != rootMount {
				report.ScannedEntries++
				report.SkippedMounts++
				continue
			}
			size, files, visited, skippedMounts, limited, err := directoryUsage(path, rootMount, report.ScannedEntries)
			if err != nil {
				return Report{}, fmt.Errorf("measure home directory entry: %w", err)
			}
			report.ScannedEntries += visited
			report.SkippedMounts += skippedMounts
			report.Entries = append(report.Entries, Entry{
				Name:  entry.Name(),
				Kind:  "directory",
				Size:  size,
				Files: files,
			})
			if limited {
				report.Partial = true
			}
		case info.Mode().IsRegular():
			report.ScannedEntries++
			report.Entries = append(report.Entries, Entry{
				Name:  entry.Name(),
				Kind:  "file",
				Size:  info.Size(),
				Files: 1,
			})
		default:
			report.ScannedEntries++
		}
		if report.Partial {
			break
		}
	}

	sort.Slice(report.Entries, func(i, j int) bool {
		if report.Entries[i].Size != report.Entries[j].Size {
			return report.Entries[i].Size > report.Entries[j].Size
		}
		return report.Entries[i].Name < report.Entries[j].Name
	})
	report.TotalEntries = uint64(len(report.Entries))
	if len(report.Entries) > maxDisplayEntries {
		report.Entries = report.Entries[:maxDisplayEntries]
		report.Truncated = true
	}
	return report, nil
}

func directoryUsage(root string, rootMount uint64, alreadyScanned uint64) (int64, uint64, uint64, uint64, bool, error) {
	var size int64
	var files, visited, skippedMounts uint64
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if errors.Is(walkErr, errEntryLimit) {
			return walkErr
		}
		if walkErr != nil {
			return walkErr
		}
		if alreadyScanned+visited >= maxEntries {
			return errEntryLimit
		}
		visited++
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if entry.IsDir() {
			entryMount, err := mountID(path)
			if err != nil {
				return err
			}
			if entryMount != rootMount {
				skippedMounts++
				return filepath.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		if info.Size() > math.MaxInt64-size {
			return errors.New("directory size exceeds int64")
		}
		size += info.Size()
		files++
		return nil
	})
	if errors.Is(err, errEntryLimit) {
		return size, files, visited, skippedMounts, true, nil
	}
	if err != nil {
		return 0, 0, 0, 0, false, err
	}
	return size, files, visited, skippedMounts, false, nil
}

func mountID(path string) (uint64, error) {
	var stat unix.Statx_t
	if err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_MNT_ID, &stat); err != nil {
		return 0, err
	}
	if stat.Mask&unix.STATX_MNT_ID == 0 {
		return 0, errors.New("filesystem did not report a mount id")
	}
	return stat.Mnt_id, nil
}

func multiplyBlocks(blocks, blockSize uint64) (int64, error) {
	if blockSize != 0 && blocks > math.MaxInt64/blockSize {
		return 0, errors.New("filesystem size exceeds int64")
	}
	return int64(blocks * blockSize), nil
}
