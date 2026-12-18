package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// systemTrashCmd is macOS's built-in trash tool (macOS 15 and later).
const systemTrashCmd = "/usr/bin/trash"

// Trash moves path to the user's Trash instead of deleting it.
// Finder's "Put Back" works on the result.
func Trash(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(abs); err != nil {
		return err
	}

	var cmd *exec.Cmd
	if _, err := os.Stat(systemTrashCmd); err == nil {
		cmd = exec.Command(systemTrashCmd, abs)
	} else {
		// Older macOS: ask Finder. The path is passed as an argument, never
		// pasted into the script, so odd file names can't break the script.
		cmd = exec.Command("osascript",
			"-e", "on run argv",
			"-e", `tell application "Finder" to delete (POSIX file (item 1 of argv) as alias)`,
			"-e", "end run",
			abs)
	}

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("move to trash: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
