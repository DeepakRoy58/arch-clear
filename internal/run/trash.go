package run

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MoveToTrash moves path into the freedesktop trash so it can be restored.
func MoveToTrash(path, home string) error {
	if home == "" {
		return errors.New("home directory is unavailable")
	}
	trash := filepath.Join(home, ".local/share/Trash")
	filesDir := filepath.Join(trash, "files")
	infoDir := filepath.Join(trash, "info")
	if err := os.MkdirAll(filesDir, 0o700); err != nil {
		return fmt.Errorf("create trash files directory: %w", err)
	}
	if err := os.MkdirAll(infoDir, 0o700); err != nil {
		return fmt.Errorf("create trash info directory: %w", err)
	}

	base := filepath.Base(path)
	name := base
	for attempt := 1; ; attempt++ {
		if _, err := os.Lstat(filepath.Join(filesDir, name)); errors.Is(err, os.ErrNotExist) {
			break
		}
		name = fmt.Sprintf("%s.%d", base, attempt)
	}
	info := fmt.Sprintf("[Trash Info]\nPath=%s\nDeletionDate=%s\n",
		strings.ReplaceAll(path, " ", "%20"),
		time.Now().Format("2006-01-02T15:04:05"),
	)
	infoPath := filepath.Join(infoDir, name+".trashinfo")
	if err := os.WriteFile(infoPath, []byte(info), 0o600); err != nil {
		return fmt.Errorf("write trash info: %w", err)
	}
	if err := os.Rename(path, filepath.Join(filesDir, name)); err != nil {
		if copyErr := copyToTrash(path, filepath.Join(filesDir, name)); copyErr != nil {
			_ = os.Remove(infoPath)
			return fmt.Errorf("move to trash: %w", err)
		}
	}
	return nil
}

func copyToTrash(source, target string) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("cross-device trash only supports regular files")
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = input.Close() }()
	output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, input); err != nil {
		_ = output.Close()
		_ = os.Remove(target)
		return err
	}
	if err := output.Close(); err != nil {
		_ = os.Remove(target)
		return err
	}
	return os.Remove(source)
}
