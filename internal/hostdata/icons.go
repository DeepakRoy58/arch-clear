package hostdata

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const maxIconBytes = 512 * 1024

var iconCache sync.Map

var iconSizes = []string{
	"scalable", "512x512", "256x256", "128x128", "96x96", "64x64", "48x48", "32x32", "24x24", "16x16",
}

var iconExtensions = []string{".svg", ".png"}

// resolveIcon turns a desktop entry Icon= value into a browser data URI.
// Unknown names return an empty string so the frontend can draw its fallback.
func resolveIcon(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	if strings.HasPrefix(name, "data:") {
		return name
	}
	if cached, ok := iconCache.Load(name); ok {
		return cached.(string)
	}
	roots := iconRoots()
	uri := resolveIconInRoots(name, roots)
	iconCache.Store(name, uri)
	return uri
}

func iconRoots() []string {
	roots := []string{"/usr/share/icons", "/usr/local/share/icons", "/usr/share/pixmaps"}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		roots = append([]string{
			filepath.Join(home, ".local/share/icons"),
			filepath.Join(home, ".icons"),
		}, roots...)
	}
	return roots
}

func resolveIconInRoots(name string, roots []string) string {
	candidates := iconCandidates(name, roots)
	for _, candidate := range candidates {
		data, ok := readIcon(candidate)
		if !ok {
			continue
		}
		mime := iconMIME(candidate)
		if mime == "" {
			continue
		}
		return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
	}
	return ""
}

func iconCandidates(name string, roots []string) []string {
	if filepath.IsAbs(name) {
		clean := filepath.Clean(name)
		for _, root := range roots {
			prefix := filepath.Clean(root) + string(filepath.Separator)
			if strings.HasPrefix(clean, prefix) {
				return []string{clean}
			}
		}
		return nil
	}
	clean := filepath.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return nil
	}
	base := strings.TrimSuffix(clean, filepath.Ext(clean))
	names := make([]string, 0, len(iconExtensions))
	for _, extension := range iconExtensions {
		names = append(names, base+extension)
	}

	seen := make(map[string]struct{})
	var candidates []string
	add := func(path string) {
		if _, exists := seen[path]; exists {
			return
		}
		seen[path] = struct{}{}
		candidates = append(candidates, path)
	}

	for _, root := range roots {
		for _, iconName := range names {
			add(filepath.Join(root, iconName))
		}
		themes, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		sort.Slice(themes, func(i, j int) bool { return themes[i].Name() < themes[j].Name() })
		for _, theme := range themes {
			if !theme.IsDir() {
				continue
			}
			for _, size := range iconSizes {
				for _, iconName := range names {
					add(filepath.Join(root, theme.Name(), size, "apps", iconName))
					add(filepath.Join(root, theme.Name(), size, iconName))
				}
			}
		}
	}
	return candidates
}

func readIcon(path string) ([]byte, bool) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxIconBytes {
		return nil, false
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}

func iconMIME(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	default:
		return ""
	}
}
