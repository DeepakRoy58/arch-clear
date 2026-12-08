package hostdata

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveIconInRootsReturnsDataURI(t *testing.T) {
	root := t.TempDir()
	iconPath := filepath.Join(root, "hicolor", "scalable", "apps", "sample.svg")
	if err := os.MkdirAll(filepath.Dir(iconPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(iconPath, []byte("<svg></svg>"), 0o644); err != nil {
		t.Fatal(err)
	}
	uri := resolveIconInRoots("sample", []string{root})
	if !strings.HasPrefix(uri, "data:image/svg+xml;base64,") {
		t.Fatalf("icon uri = %q, want svg data uri", uri)
	}
	encoded := strings.TrimPrefix(uri, "data:image/svg+xml;base64,")
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("decode icon: %v", err)
	}
	if string(data) != "<svg></svg>" {
		t.Fatalf("icon payload = %q", data)
	}
}

func TestResolveIconInRootsRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.svg")
	if err := os.WriteFile(outside, []byte("<svg></svg>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if uri := resolveIconInRoots("../outside", []string{root}); uri != "" {
		t.Fatalf("traversal icon = %q, want empty", uri)
	}
	if uri := resolveIconInRoots(outside, []string{root}); uri != "" {
		t.Fatalf("absolute icon = %q, want empty outside its root", uri)
	}
}
