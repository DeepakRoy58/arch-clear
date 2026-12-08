// Package settings persists the user's arch-clear preferences as json.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Settings is the complete persisted preference set.
type Settings struct {
	ReviewItems      string   `json:"reviewItems"`
	AISessionDays    int      `json:"aiSessionDays"`
	PackageCacheKeep int      `json:"packageCacheKeep"`
	ProjectRoots     []string `json:"projectRoots"`
	ReduceMotion     string   `json:"reduceMotion"`
	LastPlace        string   `json:"lastPlace"`
	LastPath         string   `json:"lastPath"`
}

// Defaults returns the built-in preference set.
func Defaults() Settings {
	return Settings{
		ReviewItems:      "trash",
		AISessionDays:    90,
		PackageCacheKeep: 2,
		ProjectRoots:     []string{},
		ReduceMotion:     "system",
		LastPlace:        "home",
		LastPath:         "",
	}
}

// Dir returns the xdg config directory for arch-clear.
func Dir() string {
	if base := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); base != "" {
		return filepath.Join(base, "arch-clear")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "arch-clear")
}

// Path returns the settings file path.
func Path() string {
	dir := Dir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "settings.json")
}

// Validate rejects values the rest of the app cannot honor.
func (s Settings) Validate() error {
	if s.ReviewItems != "trash" && s.ReviewItems != "delete" {
		return fmt.Errorf("unsupported review item action %q", s.ReviewItems)
	}
	switch s.AISessionDays {
	case 30, 60, 90, 180:
	default:
		return fmt.Errorf("unsupported ai session age %d", s.AISessionDays)
	}
	switch s.PackageCacheKeep {
	case 1, 2, 3, 5:
	default:
		return fmt.Errorf("unsupported package cache keep count %d", s.PackageCacheKeep)
	}
	switch s.ReduceMotion {
	case "system", "on", "off":
	default:
		return fmt.Errorf("unsupported reduce motion value %q", s.ReduceMotion)
	}
	for _, root := range s.ProjectRoots {
		if !filepath.IsAbs(root) || filepath.Clean(root) != root {
			return fmt.Errorf("project root %q is not a clean absolute path", root)
		}
	}
	if s.LastPath != "" && (!filepath.IsAbs(s.LastPath) || filepath.Clean(s.LastPath) != s.LastPath) {
		return fmt.Errorf("last path %q is not a clean absolute path", s.LastPath)
	}
	return nil
}

// Normalize sorts and de-duplicates list values.
func (s *Settings) Normalize() {
	seen := make(map[string]struct{}, len(s.ProjectRoots))
	roots := make([]string, 0, len(s.ProjectRoots))
	for _, root := range s.ProjectRoots {
		root = strings.TrimSpace(root)
		if root == "" {
			continue
		}
		if _, exists := seen[root]; exists {
			continue
		}
		seen[root] = struct{}{}
		roots = append(roots, root)
	}
	sort.Strings(roots)
	s.ProjectRoots = roots
	if s.ProjectRoots == nil {
		s.ProjectRoots = []string{}
	}
}

// Load reads the settings file, returning defaults when it does not exist.
func Load() (Settings, error) {
	path := Path()
	if path == "" {
		return Settings{}, errors.New("config directory is unavailable")
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("read settings: %w", err)
	}
	current := Defaults()
	if err := json.Unmarshal(data, &current); err != nil {
		return Settings{}, fmt.Errorf("parse settings: %w", err)
	}
	current.Normalize()
	if err := current.Validate(); err != nil {
		return Settings{}, err
	}
	return current, nil
}

// Save validates and atomically writes the settings file with owner-only access.
func Save(s Settings) error {
	s.Normalize()
	if err := s.Validate(); err != nil {
		return err
	}
	path := Path()
	if path == "" {
		return errors.New("config directory is unavailable")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".settings-*.json")
	if err != nil {
		return fmt.Errorf("create settings file: %w", err)
	}
	tempName := temp.Name()
	if _, err := temp.Write(append(data, '\n')); err != nil {
		temp.Close()
		os.Remove(tempName)
		return fmt.Errorf("write settings: %w", err)
	}
	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		os.Remove(tempName)
		return fmt.Errorf("protect settings: %w", err)
	}
	if err := temp.Close(); err != nil {
		os.Remove(tempName)
		return fmt.Errorf("close settings: %w", err)
	}
	if err := os.Rename(tempName, path); err != nil {
		os.Remove(tempName)
		return fmt.Errorf("install settings: %w", err)
	}
	return nil
}

// Reset deletes only arch-clear's own settings file.
func Reset() error {
	path := Path()
	if path == "" {
		return errors.New("config directory is unavailable")
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("reset settings: %w", err)
	}
	return nil
}
