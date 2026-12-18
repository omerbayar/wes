package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var trashTime = time.Date(2026, 12, 17, 10, 30, 0, 0, time.Local)

func TestFreedesktopTrashFile(t *testing.T) {
	root := t.TempDir()
	trashDir := filepath.Join(root, "Trash")
	file := filepath.Join(root, "my notes.txt")
	if err := os.WriteFile(file, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := freedesktopTrash(trashDir, file, trashTime); err != nil {
		t.Fatalf("freedesktopTrash: %v", err)
	}

	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		t.Errorf("original still exists (err = %v)", err)
	}
	data, err := os.ReadFile(filepath.Join(trashDir, "files", "my notes.txt"))
	if err != nil {
		t.Fatalf("trashed file: %v", err)
	}
	if string(data) != "keep me" {
		t.Errorf("trashed content = %q, want %q", data, "keep me")
	}

	info, err := os.ReadFile(filepath.Join(trashDir, "info", "my notes.txt.trashinfo"))
	if err != nil {
		t.Fatalf("trashinfo: %v", err)
	}
	for _, want := range []string{
		"[Trash Info]\n",
		"Path=" + strings.ReplaceAll(file, " ", "%20") + "\n",
		"DeletionDate=2026-12-17T10:30:00\n",
	} {
		if !strings.Contains(string(info), want) {
			t.Errorf("trashinfo = %q, missing %q", info, want)
		}
	}
}

func TestFreedesktopTrashNameClash(t *testing.T) {
	root := t.TempDir()
	trashDir := filepath.Join(root, "Trash")

	// Trash two different files that share the name a.txt.
	for i, dir := range []string{"one", "two"} {
		file := filepath.Join(root, dir, "a.txt")
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(dir), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := freedesktopTrash(trashDir, file, trashTime); err != nil {
			t.Fatalf("trash #%d: %v", i+1, err)
		}
	}

	for name, want := range map[string]string{"a.txt": "one", "a.txt.2": "two"} {
		got, err := os.ReadFile(filepath.Join(trashDir, "files", name))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if string(got) != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
		if _, err := os.Stat(filepath.Join(trashDir, "info", name+".trashinfo")); err != nil {
			t.Errorf("%s.trashinfo: %v", name, err)
		}
	}
}

func TestFreedesktopTrashDirectory(t *testing.T) {
	root := t.TempDir()
	trashDir := filepath.Join(root, "Trash")
	dir := filepath.Join(root, "project")
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := freedesktopTrash(trashDir, dir, trashTime); err != nil {
		t.Fatalf("freedesktopTrash: %v", err)
	}
	if _, err := os.Stat(filepath.Join(trashDir, "files", "project", "sub")); err != nil {
		t.Errorf("trashed directory contents missing: %v", err)
	}
}

func TestFreedesktopTrashMissing(t *testing.T) {
	root := t.TempDir()
	trashDir := filepath.Join(root, "Trash")

	if err := freedesktopTrash(trashDir, filepath.Join(root, "nope"), trashTime); err == nil {
		t.Fatal("want error for missing file, got nil")
	}
	// No half-written trash entry should be left behind.
	if entries, _ := os.ReadDir(filepath.Join(trashDir, "info")); len(entries) != 0 {
		t.Errorf("info dir has %d entries, want 0", len(entries))
	}
}
