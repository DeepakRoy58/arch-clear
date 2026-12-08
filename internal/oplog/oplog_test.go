package oplog

import (
	"os"
	"testing"
)

func TestAppendAndReadNewestFirst(t *testing.T) {
	home := t.TempDir()
	if entries, err := Read(home); err != nil || len(entries) != 0 {
		t.Fatalf("empty read = %v, %v", entries, err)
	}
	for _, entry := range []Entry{
		{Time: "2026-01-01T00:00:00Z", Action: "clean", Detail: "first", Bytes: 10, Result: "removed"},
		{Time: "2026-01-02T00:00:00Z", Action: "clean", Detail: "second", Bytes: 20, Result: "removed"},
	} {
		if err := Append(home, entry); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	entries, err := Read(home)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(entries) != 2 || entries[0].Detail != "second" || entries[1].Detail != "first" {
		t.Fatalf("entries = %+v", entries)
	}
	info, err := os.Stat(Path(home))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("log mode = %v, want 0600", info.Mode().Perm())
	}
}
