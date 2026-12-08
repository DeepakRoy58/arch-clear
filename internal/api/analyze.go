package api

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"arch-clear/internal/guard"
)

// FolderEntry is one child of an analyzed folder.
type FolderEntry struct {
	Name      string
	Path      string
	Size      int64
	Files     int64
	IsDir     bool
	Protected bool
	Reason    string
}

// FolderReport is the measured content of one folder level.
type FolderReport struct {
	Path        string
	Total       int64
	FreeBytes   int64
	VolumeTotal int64
	Entries   []FolderEntry
	Protected bool
	Reason    string
}

// AnalyzeFolder measures one folder level. An empty path means the home folder.
func (s *Service) AnalyzeFolder(path string) (FolderReport, error) {
	if strings.TrimSpace(path) == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return FolderReport{}, fmt.Errorf("home directory is unavailable")
		}
		path = home
	}
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return FolderReport{}, errors.New("folder path must be clean and absolute")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return FolderReport{}, fmt.Errorf("inspect folder: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return FolderReport{}, errors.New("folder is not a real directory")
	}

	report := FolderReport{Path: path, Entries: []FolderEntry{}}
	rootStat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return FolderReport{}, errors.New("folder has no device information")
	}
	rootDevice := uint64(rootStat.Dev)
	if free, volume, statErr := filesystemSpace(path); statErr == nil {
		report.FreeBytes = free
		report.VolumeTotal = volume
	}
	if guard.IsProtected(path) {
		report.Protected = true
		report.Reason = "protected system path"
	}

	children, err := os.ReadDir(path)
	if err != nil {
		return FolderReport{}, fmt.Errorf("read folder: %w", err)
	}
	for _, child := range children {
		if child.Type()&os.ModeSymlink != 0 {
			continue
		}
		childPath := filepath.Join(path, child.Name())
		childInfo, err := os.Lstat(childPath)
		if err != nil {
			continue
		}
		if childInfo.Mode()&os.ModeSymlink != 0 {
			continue
		}
		size, files := measure(childPath, rootDevice)
		entry := FolderEntry{Name: child.Name(), Path: childPath, Size: size, Files: files, IsDir: childInfo.IsDir()}
		if guard.IsProtected(childPath) {
			entry.Protected = true
			entry.Reason = "protected system path"
		}
		report.Entries = append(report.Entries, entry)
		report.Total += size
	}
	entries := report.Entries
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Size == entries[j].Size {
			return entries[i].Name < entries[j].Name
		}
		return entries[i].Size > entries[j].Size
	})
	report.Entries = entries
	return report, nil
}

func filesystemSpace(path string) (int64, int64, error) {
	var stats syscall.Statfs_t
	if err := syscall.Statfs(path, &stats); err != nil {
		return 0, 0, err
	}
	blockSize := int64(stats.Bsize)
	return int64(stats.Bavail) * blockSize, int64(stats.Blocks) * blockSize, nil
}

// measure sums one entry recursively, never following symlinks or crossing mounts.
func measure(path string, rootDevice uint64) (int64, int64) {
	var size, files int64
	filepath.WalkDir(path, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if stat, ok := info.Sys().(*syscall.Stat_t); ok && uint64(stat.Dev) != rootDevice {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Mode().IsRegular() {
			size += info.Size()
			files++
		}
		return nil
	})
	return size, files
}
