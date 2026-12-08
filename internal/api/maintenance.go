package api

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var journalDirectory = "/var/log/journal"

// JournalSize returns the real on-disk size of the system journal.
func (s *Service) JournalSize() (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	output, commandErr := runCommand(ctx, "journalctl", "--disk-usage")
	if commandErr == nil {
		if size := parseJournalSize(string(output)); size > 0 {
			return size, nil
		}
	}
	if size, err := directorySize(journalDirectory); err == nil && size > 0 {
		return size, nil
	}
	if commandErr != nil {
		return 0, fmt.Errorf("read journal size: %w", commandErr)
	}
	return 0, fmt.Errorf("read journal size: no journal was found")
}

// parseJournalSize reads the size word from journalctl --disk-usage output.
func parseJournalSize(output string) int64 {
	fields := strings.Fields(output)
	for index, field := range fields {
		if field != "up" || index+1 >= len(fields) {
			continue
		}
		return parseHumanBytes(fields[index+1])
	}
	return 0
}

func parseHumanBytes(text string) int64 {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0
	}
	multiplier := int64(1)
	switch text[len(text)-1] {
	case 'K':
		multiplier = 1024
	case 'M':
		multiplier = 1024 * 1024
	case 'G':
		multiplier = 1024 * 1024 * 1024
	case 'T':
		multiplier = 1024 * 1024 * 1024 * 1024
	}
	if multiplier != 1 {
		text = text[:len(text)-1]
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0
	}
	return int64(value * float64(multiplier))
}

func directorySize(root string) (int64, error) {
	var total int64
	err := filepath.WalkDir(root, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&fs.ModeSymlink != 0 || entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		total += info.Size()
		return nil
	})
	return total, err
}
