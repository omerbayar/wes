//go:build !darwin && !linux

package core

import (
	"fmt"
	"runtime"
)

// Trash is not implemented on this platform yet. It refuses rather than
// deleting, so no file is ever lost.
func Trash(path string) error {
	return fmt.Errorf("move to trash: not supported on %s yet", runtime.GOOS)
}
