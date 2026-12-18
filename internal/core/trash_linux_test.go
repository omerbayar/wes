package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTrashUsesXDGDataHome(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	file := filepath.Join(root, "a.txt")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Trash(file); err != nil {
		t.Fatalf("Trash: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "data", "Trash", "files", "a.txt")); err != nil {
		t.Errorf("file not in trash: %v", err)
	}
}
