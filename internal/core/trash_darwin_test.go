package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTrashMissingFile(t *testing.T) {
	if err := Trash(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Error("Trash on missing file: want error, got nil")
	}
}

// TestTrashSystem really moves a file to your Trash, so it only runs when
// asked for: WES_TEST_SYSTEM_TRASH=1 go test ./internal/core/
func TestTrashSystem(t *testing.T) {
	if os.Getenv("WES_TEST_SYSTEM_TRASH") != "1" {
		t.Skip("set WES_TEST_SYSTEM_TRASH=1 to move a test file to the real Trash")
	}
	file := filepath.Join(t.TempDir(), "wes-trash-test.txt")
	if err := os.WriteFile(file, []byte("wes test"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Trash(file); err != nil {
		t.Fatalf("Trash: %v", err)
	}
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		t.Errorf("file still exists after Trash (err = %v)", err)
	}
}
