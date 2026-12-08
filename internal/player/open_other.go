//go:build !windows

package player

import "os"

// openShared opens path for reading: a file elsewhere goes as it's open.
func openSharingDelete(path string) (*os.File, error) { return os.Open(path) }
