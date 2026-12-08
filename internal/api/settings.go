package api

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"arch-clear/internal/guard"
	"arch-clear/internal/health"
	"arch-clear/internal/oplog"
	"arch-clear/internal/settings"
)

// Settings returns the persisted preferences, falling back to defaults.
func (s *Service) Settings() (settings.Settings, error) {
	return settings.Load()
}

// SaveSettings validates and persists the preferences.
func (s *Service) SaveSettings(next settings.Settings) (settings.Settings, error) {
	if err := settings.Save(next); err != nil {
		return settings.Settings{}, err
	}
	return settings.Load()
}

// ResetSettings restores defaults by deleting arch-clear's own settings file.
func (s *Service) ResetSettings() (settings.Settings, error) {
	if err := settings.Reset(); err != nil {
		return settings.Settings{}, err
	}
	return settings.Defaults(), nil
}

// ClearHistory deletes only the operations log.
func (s *Service) ClearHistory() error {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return fmt.Errorf("home directory is unavailable")
	}
	if err := os.Remove(oplog.Path(home)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("clear history: %w", err)
	}
	return nil
}

// HealthReport returns the read-only system checks.
func (s *Service) HealthReport() health.Report {
	return health.Check()
}

// InstallDesktopEntry writes or removes the user desktop entry.
func (s *Service) InstallDesktopEntry(install bool) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("home directory is unavailable")
	}
	path := filepath.Join(home, ".local/share/applications/arch-clear.desktop")
	if !install {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("remove desktop entry: %w", err)
		}
		return health.NotInstalled, nil
	}
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("find executable: %w", err)
	}
	icon := ""
	if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		icon = resolved
	}
	entry := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=arch-clear
Comment=cleaner and uninstaller for arch linux
Exec=%s
Icon=%s
Terminal=false
Categories=System;Utility;
`, executable, icon)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("create applications directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(entry), 0o644); err != nil {
		return "", fmt.Errorf("write desktop entry: %w", err)
	}
	return health.Installed, nil
}

// OpenStateFolder opens the state directory in the file manager.
func (s *Service) OpenStateFolder() error {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return fmt.Errorf("home directory is unavailable")
	}
	dir := oplog.Dir(home)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "xdg-open", dir).Start(); err != nil {
		return fmt.Errorf("open state folder: %w", err)
	}
	return nil
}

// PickFolder opens the native folder picker through the runtime hook.
func (s *Service) PickFolder() (string, error) {
	if s.folderPicker == nil {
		return "", errors.New("folder picker is unavailable")
	}
	return s.folderPicker()
}

// StatePaths reports the settings, log and data locations for the about card.
type StatePaths struct {
	Settings   string
	Operations string
	Log        string
	LogSize    int64
}

// StateInfo returns the file locations shown in settings.
func (s *Service) StateInfo() StatePaths {
	home, _ := os.UserHomeDir()
	logPath := filepath.Join(home, ".local/state/arch-clear/arch-clear.log")
	info := StatePaths{
		Settings:   settings.Path(),
		Operations: oplog.Path(home),
		Log:        logPath,
	}
	if stat, err := os.Stat(logPath); err == nil {
		info.LogSize = stat.Size()
	}
	return info
}

// OpenPath opens an existing absolute directory in the file manager.
func (s *Service) OpenPath(path string) error {
	clean := filepath.Clean(path)
	if !filepath.IsAbs(clean) || clean != path {
		return errors.New("path must be a clean absolute path")
	}
	info, err := os.Lstat(clean)
	if err != nil {
		return fmt.Errorf("open path: %w", err)
	}
	if !info.IsDir() {
		clean = filepath.Dir(clean)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "xdg-open", clean).Start(); err != nil {
		return fmt.Errorf("open path: %w", err)
	}
	return nil
}

// SandboxPath reports the active ARCH_CLEAR_HOME sandbox, or an empty string.
func (s *Service) SandboxPath() string {
	root, err := guard.SandboxHome(os.Getenv("ARCH_CLEAR_HOME"))
	if err != nil {
		return ""
	}
	return root
}

// License is the project license shown in about.
func (s *Service) License() string {
	return "mit"
}

// trimPath keeps the middle of long paths for compact display.
func trimPath(path string, max int) string {
	if len(path) <= max || max < 8 {
		return path
	}
	head := max / 2
	tail := max - head - 1
	return path[:head] + "…" + path[len(path)-tail:]
}
