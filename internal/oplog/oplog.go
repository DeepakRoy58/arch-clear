// Package oplog records completed operations in the user's state directory.
package oplog

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Entry is one completed operation.
type Entry struct {
	Time   string `json:"time"`
	Action string `json:"action"`
	Detail string `json:"detail"`
	Bytes  int64  `json:"bytes"`
	Result string `json:"result"`
}

// Dir returns the arch-clear state directory for home.
func Dir(home string) string {
	return filepath.Join(home, ".local", "state", "arch-clear")
}

// Path returns the operations log file for home.
func Path(home string) string {
	return filepath.Join(Dir(home), "operations.log")
}

// Append writes one entry as a json line with owner-only permissions.
func Append(home string, entry Entry) error {
	if entry.Time == "" {
		entry.Time = time.Now().UTC().Format(time.RFC3339)
	}
	if err := os.MkdirAll(Dir(home), 0o700); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}
	file, err := os.OpenFile(Path(home), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("open operations log: %w", err)
	}
	data, err := json.Marshal(entry)
	if err != nil {
		_ = file.Close()
		return fmt.Errorf("encode operation: %w", err)
	}
	if _, err := file.Write(append(data, '\n')); err != nil {
		_ = file.Close()
		return fmt.Errorf("write operation: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close operations log: %w", err)
	}
	return nil
}

// Read returns the newest entries first.
func Read(home string) ([]Entry, error) {
	file, err := os.Open(Path(home))
	if os.IsNotExist(err) {
		return []Entry{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open operations log: %w", err)
	}
	defer func() { _ = file.Close() }()

	entries := make([]Entry, 0)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		var entry Entry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read operations log: %w", err)
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Time > entries[j].Time })
	return entries, nil
}
