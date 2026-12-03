package flatpak

import (
	"fmt"
	"os/exec"
	"strings"
)

// FlatpakInfo holds information about a flatpak application.
type FlatpakInfo struct {
	// Name is the flatpak application ID.
	Name string
	// Version is the flatpak version.
	Version string
	// Size is the application size in bytes.
	Size int64
	// IsInstalled indicates if the flatpak is currently installed.
	IsInstalled bool
	// ApplicationName is the human-readable application name.
	ApplicationName string
}

// ScanInstalledFlatpaks scans all installed flatpak applications.
func ScanInstalledFlatpaks() ([]FlatpakInfo, error) {
	cmd := exec.Command("flatpak", "list", "--app", "--columns", "application,version,size,uninstall")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run flatpak list: %w", err)
	}

	var apps []FlatpakInfo
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		fields := strings.Split(line, "|")
		if len(fields) >= 4 {
			sizeStr := strings.TrimSpace(fields[2])
			size, _ := parseSize(sizeStr)
			apps = append(apps, FlatpakInfo{
				Name:            strings.TrimSpace(fields[0]),
				Version:         strings.TrimSpace(fields[1]),
				Size:            size,
				IsInstalled:     true,
				ApplicationName: strings.TrimSpace(fields[0]),
			})
		}
	}

	return apps, nil
}

// ScanUnusedFlatpaks scans for flatpak unused runtimes.
func ScanUnusedFlatpaks() ([]FlatpakInfo, error) {
	cmd := exec.Command("flatpak", "unused")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run flatpak unused: %w", err)
	}

	var items []FlatpakInfo
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) >= 2 {
			sizeStr := "0"
			if len(fields) >= 3 {
				sizeStr = strings.TrimSpace(fields[2])
			}
			size, _ := parseSize(sizeStr)
			items = append(items, FlatpakInfo{
				Name:            strings.TrimSpace(fields[0]),
				Version:         strings.TrimSpace(fields[1]),
				Size:            size,
				IsInstalled:     false,
				ApplicationName: strings.TrimSpace(fields[0]),
			})
		}
	}

	return items, nil
}

// GetFlatpakRemovalPreview gets the files that would be removed when uninstalling a flatpak.
func GetFlatpakRemovalPreview(flatpakID string) ([]string, int64, error) {
	cmd := exec.Command("flatpak", "uninstall", "--dry-run", "--delete-data", flatpakID)
	output, err := cmd.Output()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to run flatpak uninstall --dry-run %s: %w", flatpakID, err)
	}

	paths := strings.Split(strings.TrimSpace(string(output)), "\n")
	var files []string
	var totalSize int64

	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		files = append(files, path)
	}

	return files, totalSize, nil
}

// parseSize parses a human-readable size string to bytes.
func parseSize(s string) (int64, error) {
	s = strings.TrimSpace(s)
	switch {
	case strings.HasSuffix(s, " GB") || strings.HasSuffix(s, " gb"):
		val := strings.TrimSuffix(s, " GB")
		val = strings.TrimSuffix(val, " gb")
		var f float64
		if _, err := fmt.Sscanf(val, "%f", &f); err == nil {
			return int64(f * 1024 * 1024 * 1024), nil
		}
	case strings.HasSuffix(s, " MB") || strings.HasSuffix(s, " mb"):
		val := strings.TrimSuffix(s, " MB")
		val = strings.TrimSuffix(val, " mb")
		var f float64
		if _, err := fmt.Sscanf(val, "%f", &f); err == nil {
			return int64(f * 1024 * 1024), nil
		}
	case strings.HasSuffix(s, " KB") || strings.HasSuffix(s, " kb"):
		val := strings.TrimSuffix(s, " KB")
		val = strings.TrimSuffix(val, " kb")
		var f float64
		if _, err := fmt.Sscanf(val, "%f", &f); err == nil {
			return int64(f * 1024), nil
		}
	case strings.HasSuffix(s, " B") || strings.HasSuffix(s, " b"):
		val := strings.TrimSuffix(s, " B")
		val = strings.TrimSuffix(val, " b")
		var i int64
		if _, err := fmt.Sscanf(val, "%d", &i); err == nil {
			return i, nil
		}
	}
	return 0, fmt.Errorf("cannot parse size: %s", s)
}