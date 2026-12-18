package core

import (
	"os"
	"path/filepath"
	"time"
)

// Trash moves path to the user's trash instead of deleting it.
// On Linux this is $XDG_DATA_HOME/Trash (default ~/.local/share/Trash).
func Trash(path string) error {
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dataHome = filepath.Join(home, ".local", "share")
	}
	return freedesktopTrash(filepath.Join(dataHome, "Trash"), path, time.Now())
}
