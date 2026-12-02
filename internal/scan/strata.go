package scan

import (
	"os"
	"path/filepath"
	"strings"
)

// Strata represents the disk scan results organized by folder hierarchy.
type Strata struct {
	// RootPath is the top-level directory that was scanned.
	RootPath string
	// Folders are the child folders of the root, sorted by size.
	Folders []Folder
	// TotalSize is the total size of all scanned items.
	TotalSize int64
	// FileCount is the total number of files.
	FileCount int
}

// Folder represents a directory entry in the strata view.
type Folder struct {
	// Path is the folder path relative to the root.
	Path string
	// Name is the folder name.
	Name string
	// Size is the total size of the folder.
	Size int64
	// ChildFolders are subfolders, sorted by size (largest first).
	ChildFolders []Folder
	// IsFile indicates if this is a file rather than a directory.
	IsFile bool
	// Dust indicates if this folder is too small to be shown individually
	// (merged into the "dust" category).
	Dust bool
}

// ScanStrata performs a single scan of the given path and returns the strata structure.
// It walks the directory tree, aggregates folder sizes, and returns the results
// organized for the UI strata view.
func ScanStrata(rootPath string) (*Strata, error) {
	absPath, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}

	rootInfo, err := os.Stat(absPath)
	if err != nil {
		return nil, err
	}

	if !rootInfo.IsDir() {
		return nil, os.ErrNotExist
	}

	strata := &Strata{
		RootPath:   absPath,
		Folders:    nil,
		TotalSize:  0,
		FileCount:  0,
	}

	// Walk the directory and collect folders
	var walkFn filepath.WalkFunc = func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// Skip errors (permission denied, etc.)
			if os.IsNotExist(err) {
				return nil
			}
			// Optionally log or handle other errors
			return nil
		}

		// Skip the root itself
		if path == absPath {
			return nil
		}

		relPath, err := filepath.Rel(absPath, path)
		if err != nil {
			return nil
		}

		// Skip pseudo-filesystems and mount points
		if isPseudoFilesystem(relPath) {
			return nil
		}

		// Count file size if it's a file
		if !info.IsDir() {
			strata.TotalSize += info.Size()
			strata.FileCount++
		}

		return nil
	}

	err = filepath.Walk(absPath, walkFn)
	if err != nil {
		return nil, err
	}

	// Collect top-level folders
	entries, err := os.ReadDir(absPath)
	if err != nil {
		return nil, err
	}

	var folders []Folder
	for _, entry := range entries {
		// Skip hidden directories by default, or include them?
		// For now, include all
		if entry.Name() == "." {
			continue
		}

		fullPath := filepath.Join(absPath, entry.Name())
		entryInfo, err := os.Stat(fullPath)
		if err != nil {
			continue
		}

		if entryInfo.IsDir() {
			// Calculate size of this directory
			dirSize, dirFileCount := calcDirSize(fullPath)

			folder := Folder{
				Path:       fullPath,
				Name:       entry.Name(),
				Size:       dirSize,
				ChildFolders: nil,
				IsFile:     false,
				Dust:       dirSize < 1024*1024, // 1 MB threshold
			}
			folders = append(folders, folder)
			strata.TotalSize += dirSize
			strata.FileCount += dirFileCount
		}
	}

	// Sort folders by size (largest first)
	strata.Folders = sortFolders(folders)

	return strata, nil
}

// calcDirSize calculates the total size and file count of a directory.
func calcDirSize(path string) (int64, int) {
	var totalSize int64
	var fileCount int

	filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !info.IsDir() {
			totalSize += info.Size()
			fileCount++
		}
		return nil
	})

	return totalSize, fileCount
}

// sortFolders sorts folders by size in descending order.
func sortFolders(folders []Folder) []Folder {
	// Simple bubble sort for small numbers, or use sort.Slice
	var sorted = make([]Folder, len(folders))
	copy(sorted, folders)

	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Size > sorted[i].Size {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	return sorted
}

// isPseudoFilesystem checks if a path is a pseudo-filesystem or mount point
// that should be skipped during scanning.
func isPseudoFilesystem(path string) bool {
	// Common pseudo-filesystems and mount points to skip
	pfs := []string{
		"/proc",
		"/sys",
		"/dev",
		"/run",
		"/tmp",
		"/var/tmp",
	}

	for _, pf := range pfs {
		if strings.HasPrefix(path, pf+"/") || path == pf {
			return true
		}
	}
	return false
}