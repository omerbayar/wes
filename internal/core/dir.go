// Package core holds wes's UI-independent logic.
package core

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Entry is a single item inside a directory.
type Entry struct {
	Name string
	// IsDir is true for directories and for symlinks that point to one,
	// so that both can be opened the same way.
	IsDir     bool
	IsSymlink bool
	Size      int64     // in bytes; meaningful for regular files only
	ModTime   time.Time // last modification time
}

// Hidden reports whether the entry is hidden by Unix convention: its name
// starts with a dot.
func (e Entry) Hidden() bool {
	return strings.HasPrefix(e.Name, ".")
}

// ListDir returns the entries of the directory at path, directories first,
// each group sorted by name, ignoring case.
func ListDir(path string) ([]Entry, error) {
	des, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(des))
	for _, de := range des {
		e := Entry{Name: de.Name(), IsDir: de.IsDir()}

		// Info can fail if the file vanished since ReadDir; keep the entry
		// with zero size and time rather than failing the whole listing.
		if info, err := de.Info(); err == nil {
			e.Size = info.Size()
			e.ModTime = info.ModTime()
		}

		if de.Type()&fs.ModeSymlink != 0 {
			e.IsSymlink = true
			// os.Stat follows the link; a broken link just stays a file.
			if target, err := os.Stat(filepath.Join(path, de.Name())); err == nil {
				e.IsDir = target.IsDir()
			}
		}

		entries = append(entries, e)
	}

	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		if la, lb := strings.ToLower(a.Name), strings.ToLower(b.Name); la != lb {
			return la < lb
		}
		return a.Name < b.Name
	})
	return entries, nil
}
