package api

import (
	"strings"
	"testing"
)

func TestParseMountInfoKeepsRealFilesystems(t *testing.T) {
	fixture := strings.Join([]string{
		"22 1 0:21 / /proc rw,nosuid - proc proc rw",
		"23 1 0:22 / /sys rw - sysfs sysfs rw",
		"24 1 0:5 / /dev rw - devtmpfs devtmpfs rw",
		"25 1 0:23 / /run rw - tmpfs tmpfs rw",
		"26 1 8:1 / / rw - ext4 /dev/sda1 rw",
		"27 1 8:2 / /home rw - btrfs /dev/sda2 rw",
		"28 1 8:3 / /data rw - xfs /dev/sda3 rw",
	}, "\n")
	drives := parseMountInfo(strings.NewReader(fixture))
	if len(drives) != 3 {
		t.Fatalf("drives = %+v, want exactly 3 real filesystems", drives)
	}
	got := []string{drives[0].Path, drives[1].Path, drives[2].Path}
	want := []string{"/", "/home", "/data"}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("drives = %v, want %v", got, want)
		}
	}
}

func TestParseBookmarksReadsTwoRows(t *testing.T) {
	places := parseBookmarks("file:///tmp/one One\nfile:///tmp/two\n# comment\n")
	if len(places) != 2 {
		t.Fatalf("places = %+v, want 2 rows", places)
	}
	if places[0].Label != "One" || places[1].Label != "two" {
		t.Fatalf("labels = %q, %q", places[0].Label, places[1].Label)
	}
	if places[1].Path != "/tmp/two" {
		t.Fatalf("path = %q", places[1].Path)
	}
}
