package api

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

// Place is one navigable location or drive.
type Place struct {
	Path  string
	Label string
	Kind  string
	Used  int64
	Total int64
}

// Places groups the analyzer's navigation targets.
type Places struct {
	Places  []Place
	Folders []Place
	Drives  []Place
	System  []Place
}

var realFilesystems = map[string]bool{
	"ext4": true, "btrfs": true, "xfs": true, "f2fs": true, "vfat": true, "exfat": true,
	"ntfs": true, "ntfs3": true, "fuseblk": true, "nfs": true, "nfs4": true, "cifs": true,
}

var skippedMountpoints = map[string]bool{
	"/proc": true, "/sys": true, "/dev": true, "/run": true,
}

// Places returns places, xdg folders, drives and system folders.
func (s *Service) Places() (Places, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return Places{}, fmt.Errorf("home directory is unavailable")
	}
	result := Places{}
	result.Places = append(result.Places, Place{Path: home, Label: "home", Kind: "place"})
	result.Places = append(result.Places, Place{Path: "/", Label: "filesystem", Kind: "place"})
	result.Places = append(result.Places, readBookmarks(home)...)

	result.Folders = append(result.Folders, readXDGDirs(home)...)
	for _, path := range []string{
		filepath.Join(home, ".local/share/Trash"), filepath.Join(home, ".cache"),
		filepath.Join(home, ".config"), filepath.Join(home, ".local/share"),
	} {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			result.Folders = append(result.Folders, Place{Path: path, Label: filepath.Base(path), Kind: "folder"})
		}
	}

	drives, err := readDrives()
	if err != nil {
		return Places{}, err
	}
	result.Drives = drives

	for _, path := range []string{"/var", "/usr", "/opt", "/tmp"} {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			result.System = append(result.System, Place{Path: path, Label: path, Kind: "system"})
		}
	}
	return result, nil
}

func readBookmarks(home string) []Place {
	data, err := os.ReadFile(filepath.Join(home, ".config/gtk-3.0/bookmarks"))
	if err != nil {
		return nil
	}
	return parseBookmarks(string(data))
}

func parseBookmarks(data string) []Place {
	places := []Place{}
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		uri, label, _ := strings.Cut(line, " ")
		path := strings.TrimPrefix(uri, "file://")
		if path == uri || path == "" {
			continue
		}
		path = strings.ReplaceAll(path, "%20", " ")
		label = strings.TrimSpace(label)
		if label == "" {
			label = filepath.Base(path)
		}
		places = append(places, Place{Path: path, Label: label, Kind: "bookmark"})
	}
	return places
}

func readXDGDirs(home string) []Place {
	data, err := os.ReadFile(filepath.Join(home, ".config/user-dirs.dirs"))
	if err != nil {
		return nil
	}
	order := []string{"DESKTOP", "DOCUMENTS", "DOWNLOAD", "MUSIC", "PICTURES", "VIDEOS"}
	values := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if !found {
			continue
		}
		key = strings.TrimPrefix(key, "XDG_")
		key = strings.TrimSuffix(key, "_DIR")
		value = strings.Trim(value, "\"")
		value = strings.ReplaceAll(value, "$HOME", home)
		values[key] = value
	}
	folders := []Place{}
	for _, key := range order {
		path := values[key]
		if path == "" || path == home {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			folders = append(folders, Place{Path: path, Label: strings.ToLower(key), Kind: "folder"})
		}
	}
	return folders
}

func readDrives() ([]Place, error) {
	file, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return nil, fmt.Errorf("read mounts: %w", err)
	}
	defer func() { _ = file.Close() }()
	drives := parseMountInfo(file)
	for index := range drives {
		var stats syscall.Statfs_t
		if err := syscall.Statfs(drives[index].Path, &stats); err != nil {
			continue
		}
		drives[index].Total = int64(stats.Blocks) * int64(stats.Bsize)
		drives[index].Used = (int64(stats.Blocks) - int64(stats.Bfree)) * int64(stats.Bsize)
	}
	filtered := drives[:0]
	for _, drive := range drives {
		if drive.Total > 0 {
			filtered = append(filtered, drive)
		}
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].Path < filtered[j].Path })
	return filtered, nil
}

func parseMountInfo(reader interface{ Read([]byte) (int, error) }) []Place {
	seen := map[string]bool{}
	drives := []Place{}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		separator := -1
		for index, field := range fields {
			if field == "-" {
				separator = index
				break
			}
		}
		if separator < 0 || separator+2 >= len(fields) || len(fields) < 5 {
			continue
		}
		mountpoint := fields[4]
		fstype := fields[separator+1]
		source := fields[separator+2]
		if !realFilesystems[fstype] || skippedMountpoints[mountpoint] || seen[mountpoint] {
			continue
		}
		seen[mountpoint] = true
		label := mountpoint
		if names, err := os.ReadDir("/dev/disk/by-label"); err == nil {
			for _, name := range names {
				target, err := filepath.EvalSymlinks(filepath.Join("/dev/disk/by-label", name.Name()))
				if err == nil && target == source {
					label = fmt.Sprintf("%s · %s", name.Name(), mountpoint)
				}
			}
		}
		drives = append(drives, Place{Path: mountpoint, Label: label, Kind: "drive"})
	}
	return drives
}
