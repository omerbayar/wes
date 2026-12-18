package core

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// freedesktopTrash moves path into trashDir (normally ~/.local/share/Trash)
// following the FreeDesktop.org Trash specification, which Linux desktops
// (GNOME, KDE, ...) use. Files can then be restored from the desktop's trash.
//
// It has no build tag so its tests run on every platform; only Linux uses it.
func freedesktopTrash(trashDir, path string, now time.Time) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(abs); err != nil {
		return err
	}

	filesDir := filepath.Join(trashDir, "files")
	infoDir := filepath.Join(trashDir, "info")
	for _, d := range []string{filesDir, infoDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}

	base := filepath.Base(abs)
	for i := 1; ; i++ {
		name := base
		if i > 1 {
			name = fmt.Sprintf("%s.%d", base, i)
		}

		// The spec reserves a name by creating its .trashinfo file
		// exclusively (O_EXCL): if two programs trash "a.txt" at once,
		// only one wins the name and the other tries "a.txt.2".
		infoPath := filepath.Join(infoDir, name+".trashinfo")
		f, err := os.OpenFile(infoPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}

		dest := filepath.Join(filesDir, name)
		if _, err := os.Lstat(dest); err == nil {
			// Stray file without info; leave it alone and pick another name.
			f.Close()
			os.Remove(infoPath)
			continue
		}

		_, err = fmt.Fprintf(f, "[Trash Info]\nPath=%s\nDeletionDate=%s\n",
			(&url.URL{Path: abs}).EscapedPath(), now.Format("2006-01-02T15:04:05"))
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err == nil {
			err = os.Rename(abs, dest)
		}
		if err != nil {
			os.Remove(infoPath) // undo the reservation; the original is untouched
			return fmt.Errorf("move to trash: %w", err)
		}
		return nil
	}
}
