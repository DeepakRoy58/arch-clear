package frontend

import (
	"io/fs"
	"testing"
)

func TestEmbeddedIndexExists(t *testing.T) {
	index, err := fs.ReadFile(FS, "dist/index.html")
	if err != nil {
		t.Fatalf("read embedded frontend index: %v", err)
	}
	if len(index) == 0 {
		t.Fatal("embedded frontend index is empty")
	}
}
