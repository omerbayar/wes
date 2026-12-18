package core

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// names returns just the names of entries, to keep comparisons readable.
func names(entries []Entry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Name
	}
	return out
}

func TestListDir(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"zeta", "alpha", "Beta"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"b.txt", "a.txt", "C.txt"} {
		if err := os.WriteFile(filepath.Join(root, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := ListDir(root)
	if err != nil {
		t.Fatalf("ListDir: %v", err)
	}

	// Directories first, then files; case does not affect the order.
	want := []string{"alpha", "Beta", "zeta", "a.txt", "b.txt", "C.txt"}
	if !reflect.DeepEqual(names(got), want) {
		t.Errorf("ListDir names = %v, want %v", names(got), want)
	}
	for _, e := range got[:3] {
		if !e.IsDir {
			t.Errorf("%s: IsDir = false, want true", e.Name)
		}
	}
	for _, e := range got[3:] {
		if e.IsDir {
			t.Errorf("%s: IsDir = true, want false", e.Name)
		}
	}
}

func TestListDirEmpty(t *testing.T) {
	got, err := ListDir(t.TempDir())
	if err != nil {
		t.Fatalf("ListDir: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("ListDir = %+v, want empty", got)
	}
}

func TestListDirMissing(t *testing.T) {
	if _, err := ListDir(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Error("ListDir on missing dir: want error, got nil")
	}
}

func TestListDirSizeAndTime(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "hello.txt")
	if err := os.WriteFile(file, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	mtime := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
	if err := os.Chtimes(file, mtime, mtime); err != nil {
		t.Fatal(err)
	}

	got, err := ListDir(root)
	if err != nil {
		t.Fatalf("ListDir: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("ListDir = %+v, want one entry", got)
	}
	if got[0].Size != 5 {
		t.Errorf("Size = %d, want 5", got[0].Size)
	}
	if !got[0].ModTime.Equal(mtime) {
		t.Errorf("ModTime = %v, want %v", got[0].ModTime, mtime)
	}
}

func TestListDirSymlinks(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "real"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(root, "link-to-dir")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing", filepath.Join(root, "broken")); err != nil {
		t.Fatal(err)
	}

	got, err := ListDir(root)
	if err != nil {
		t.Fatalf("ListDir: %v", err)
	}
	byName := map[string]Entry{}
	for _, e := range got {
		byName[e.Name] = e
	}

	if e := byName["link-to-dir"]; !e.IsSymlink || !e.IsDir {
		t.Errorf("link-to-dir = %+v, want IsSymlink and IsDir", e)
	}
	if e := byName["broken"]; !e.IsSymlink || e.IsDir {
		t.Errorf("broken = %+v, want IsSymlink and not IsDir", e)
	}
	if e := byName["real"]; e.IsSymlink || !e.IsDir {
		t.Errorf("real = %+v, want plain directory", e)
	}
}

func TestEntryHidden(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{".git", true},
		{".DS_Store", true},
		{"notes.txt", false},
		{"file.with.dots", false},
	}
	for _, tt := range tests {
		if got := (Entry{Name: tt.name}).Hidden(); got != tt.want {
			t.Errorf("Entry{%q}.Hidden() = %v, want %v", tt.name, got, tt.want)
		}
	}
}
