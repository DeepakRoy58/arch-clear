package guard

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestIsProtectedUsesPathComponents(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	tests := []struct {
		path string
		want bool
	}{
		{"/", true},
		{"/usr", true},
		{"/usr/local/bin", true},
		{"/usrx", false},
		{filepath.Join(home, ".ssh", "id"), true},
		{filepath.Join(home, ".ssh-copy", "id"), false},
		{"relative/path", true},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			if got := IsProtected(test.path); got != test.want {
				t.Fatalf("IsProtected(%q) = %t, want %t", test.path, got, test.want)
			}
		})
	}
}

func TestValidatePathReturnsRelativeChild(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "cache", "entry")
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}

	relative, err := ValidatePath(target, root)
	if err != nil {
		t.Fatalf("ValidatePath: %v", err)
	}
	if relative != filepath.Join("cache", "entry") {
		t.Fatalf("relative path = %q", relative)
	}
}

func TestValidatePathRejectsRootAndOutsidePaths(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := ValidatePath(root, root); !errors.Is(err, ErrOutsideRoot) {
		t.Fatalf("ValidatePath(root) error = %v, want ErrOutsideRoot", err)
	}
	if _, err := ValidatePath(outside, root); !errors.Is(err, ErrOutsideRoot) {
		t.Fatalf("ValidatePath(outside) error = %v, want ErrOutsideRoot", err)
	}
}

func TestValidatePathRejectsProtectedRoots(t *testing.T) {
	if _, err := ValidatePath("/tmp/not-inspected", "/"); !errors.Is(err, ErrProtectedPath) {
		t.Fatalf("ValidatePath(system root) error = %v, want ErrProtectedPath", err)
	}
}

func TestValidatePathRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "keep")
	if err := os.WriteFile(target, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "escape")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}

	if _, err := ValidatePath(filepath.Join(link, "keep"), root); !errors.Is(err, ErrSymlink) {
		t.Fatalf("ValidatePath(symlink) error = %v, want ErrSymlink", err)
	}
}

func TestAllowedRootDoesNotExposeSystemRoot(t *testing.T) {
	if got := GetAllowedRoot("system"); got != "" {
		t.Fatalf("system allowed root = %q, want empty", got)
	}
	if got := GetAllowedRoot("browserCache"); got != "" {
		t.Fatalf("generic browser allowed root = %q, want empty", got)
	}
}

func TestIsPathInAllowedRootUsesComponentBoundaries(t *testing.T) {
	root := filepath.Join(t.TempDir(), "cache")
	tests := []struct {
		path string
		want bool
	}{
		{root, true},
		{filepath.Join(root, "entry"), true},
		{root + "-backup", false},
		{"relative", false},
	}
	for _, test := range tests {
		if got := IsPathInAllowedRoot(test.path, root); got != test.want {
			t.Errorf("IsPathInAllowedRoot(%q, %q) = %t, want %t", test.path, root, got, test.want)
		}
	}
}
