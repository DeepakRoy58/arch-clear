package pkgs

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// PacmanInfo holds information about a pacman package.
type PacmanInfo struct {
	// Name is the package name.
	Name string
	// Version is the package version.
	Version string
	// Size is the package size in bytes.
	Size int64
	// InstalledDate is the install date.
	InstalledDate string
	// Description is the package description.
	Description string
	// IsExplicit indicates if the package was explicitly installed.
	IsExplicit bool
	// IsForeign indicates if the package is from AUR.
	IsForeign bool
}

// PackageQuery holds the result of a pacman query.
type PackageQuery struct {
	Name        string
	Version     string
	Description string
	Size        int64
	Installed   bool
}

// ScanInstalledPackages scans all explicitly installed pacman packages.
// It returns a list of packages with their details.
func ScanInstalledPackages() ([]PackageQuery, error) {
	cmd := exec.Command("pacman", "-Q")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run pacman -Q: %w", err)
	}

	var packages []PackageQuery
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		parts := strings.SplitN(line, " ", 2)
		if len(parts) >= 2 {
			name := parts[0]
			version := parts[1]
			packages = append(packages, PackageQuery{
				Name:      name,
				Version:   version,
				Installed: true,
			})
		}
	}

	return packages, nil
}

// ScanOrphans scans for orphaned pacman packages.
// Orphaned packages are explicitly installed packages that are no longer
// required as dependencies by any other installed package.
func ScanOrphans() ([]PackageQuery, error) {
	cmd := exec.Command("pacman", "-Qdtq")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run pacman -Qdtq: %w", err)
	}

	var orphans []PackageQuery
	if output == nil || strings.TrimSpace(string(output)) == "" {
		return orphans, nil
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, " ", 2)
		if len(parts) >= 1 {
			orphans = append(orphans, PackageQuery{
				Name:      parts[0],
				Installed: true,
			})
		}
	}

	return orphans, nil
}

// GetPackageDetails gets detailed information about a specific package.
func GetPackageDetails(name string) (*PacmanInfo, error) {
	// Query package information
	cmd := exec.Command("pacman", "-Qi", name)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run pacman -Qi %s: %w", name, err)
	}

	info := &PacmanInfo{
		Name: name,
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "Name"):
			info.Name = strings.TrimSpace(strings.TrimPrefix(line, "Name"))
		case strings.HasPrefix(line, "Version"):
			info.Version = strings.TrimSpace(strings.TrimPrefix(line, "Version"))
		case strings.HasPrefix(line, "Description"):
			info.Description = strings.TrimSpace(strings.TrimPrefix(line, "Description"))
		case strings.HasPrefix(line, "Size"):
			sizeStr := strings.TrimSpace(strings.TrimPrefix(line, "Size"))
			// Parse size - remove " bytes" suffix if present
			sizeStr = strings.TrimSuffix(sizeStr, " bytes")
			sizeStr = strings.TrimSpace(sizeStr)
			if sizeStr != "" {
				var size int64
				if _, err := fmt.Sscanf(sizeStr, "%d", &size); err == nil {
					info.Size = size
				}
			}
		case strings.HasPrefix(line, "Installed"):
			// Package is installed
			info.IsExplicit = !strings.Contains(line, "required")
		}
	}

	return info, nil
}

// GetPackageRemovalPreview gets the exact list of packages that would be removed
// if this package is removed, using pacman -Rns --print.
func GetPackageRemovalPreview(name string) ([]string, int64, error) {
	cmd := exec.Command("pacman", "-Rns", "--print", name)
	output, err := cmd.Output()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to run pacman -Rns --print %s: %w", name, err)
	}

	// Parse the output - each line is a file path
	paths := strings.Split(strings.TrimSpace(string(output)), "\n")
	var files []string
	var totalSize int64

	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		files = append(files, path)

		// Get file size
		info, err := os.Stat(path)
		if err == nil {
			totalSize += info.Size()
		}
	}

	return files, totalSize, nil
}