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
	Name       string
	Path       string
	Size       int64
	Files      int64
	IsDir      bool
	Protected  bool
	Reason     string
	Mount      bool
	NoAccess   bool
	CanMark    bool
	MarkReason string
}

// FolderReport is the measured content of one folder level.
type FolderReport struct {
	Path        string
	Total       int64
	FreeBytes   int64
	VolumeTotal int64
	Entries     []FolderEntry
	Protected   bool
	Reason      string
	Unreadable  int
	Running     bool
}

// CancelAnalyze asks a running AnalyzeFolder walk to stop at the next entry.
func (s *Service) CancelAnalyze() {
	s.analyzeStop.Store(true)
}

// FolderMtime returns the modification time of a folder for change polling.
func (s *Service) FolderMtime(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("stat folder: %w", err)
	}
	if !info.IsDir() {
		return 0, errors.New("path is not a folder")
	}
	return info.ModTime().UnixNano(), nil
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

	s.analyzeStop.Store(false)
	stopped := func() bool { return s.analyzeStop.Load() }
	report := FolderReport{Path: path, Entries: []FolderEntry{}, Running: true}
	s.setProgress(report)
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
	home, _ := os.UserHomeDir()
	for _, child := range children {
		if child.Type()&os.ModeSymlink != 0 {
			continue
		}
		childPath := filepath.Join(path, child.Name())
		if isSkippedMount(childPath) {
			continue
		}
		childInfo, err := os.Lstat(childPath)
		if err != nil {
			continue
		}
		if childInfo.Mode()&os.ModeSymlink != 0 {
			continue
		}
		entry := FolderEntry{Name: child.Name(), Path: childPath, IsDir: childInfo.IsDir()}
		if childInfo.IsDir() {
			if stat, ok := childInfo.Sys().(*syscall.Stat_t); ok && uint64(stat.Dev) != rootDevice {
				entry.Mount = true
			} else {
				entry.Size, entry.Files = measure(childPath, rootDevice, stopped)
			}
			if handle, openErr := os.Open(childPath); openErr != nil {
				entry.NoAccess = true
				report.Unreadable++
			} else {
				_ = handle.Close()
			}
		} else {
			entry.Size, entry.Files = measure(childPath, rootDevice, stopped)
		}
		if guard.IsProtected(childPath) {
			entry.Protected = true
			if home != "" && (childPath == home || strings.HasPrefix(childPath, home+string(filepath.Separator))) {
				entry.Reason = "protected"
			} else {
				entry.Reason = "system path, use clean"
			}
		}
		entry.MarkReason = MarkForbidden(childPath)
		entry.CanMark = entry.MarkReason == ""
		report.Entries = append(report.Entries, entry)
		report.Total += entry.Size
		s.setProgress(report)
	}
	entries := report.Entries
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Size == entries[j].Size {
			return entries[i].Name < entries[j].Name
		}
		return entries[i].Size > entries[j].Size
	})
	report.Entries = entries
	report.Running = false
	s.setProgress(report)
	return report, nil
}

// AnalyzeProgress returns the partial report of the running or last scan.
func (s *Service) AnalyzeProgress() FolderReport {
	s.analyzeMu.Lock()
	defer s.analyzeMu.Unlock()
	report := s.analyzePart
	report.Entries = append([]FolderEntry(nil), s.analyzePart.Entries...)
	return report
}

func (s *Service) setProgress(report FolderReport) {
	s.analyzeMu.Lock()
	s.analyzePart = FolderReport{
		Path: report.Path, Total: report.Total, FreeBytes: report.FreeBytes,
		VolumeTotal: report.VolumeTotal, Entries: append([]FolderEntry(nil), report.Entries...),
		Protected: report.Protected, Reason: report.Reason, Unreadable: report.Unreadable,
		Running: report.Running,
	}
	s.analyzeMu.Unlock()
}

// MarkForbidden reports why path cannot be marked for removal.
func MarkForbidden(path string) string {
	if !filepath.IsAbs(path) {
		return "protected"
	}
	home, _ := os.UserHomeDir()
	if home != "" && (path == home || strings.HasPrefix(path, home+string(filepath.Separator))) {
		if guard.IsProtected(path) {
			return "protected"
		}
		return ""
	}
	if guard.IsProtected(path) {
		return "system path, use clean"
	}
	return "system path, use clean"
}

func isSkippedMount(path string) bool {
	switch path {
	case "/proc", "/sys", "/dev", "/run":
		return true
	}
	return false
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
func measure(path string, rootDevice uint64, stopped func() bool) (int64, int64) {
	var size, files int64
	_ = filepath.WalkDir(path, func(current string, entry fs.DirEntry, walkErr error) error {
		if stopped != nil && stopped() {
			return filepath.SkipAll
		}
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
