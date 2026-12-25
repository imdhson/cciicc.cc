//go:build !windows

package storage

import "os"

// HardenUploadedFile removes execute permissions and restricts access to owner read/write on POSIX systems.
func HardenUploadedFile(path string) error {
	return os.Chmod(path, 0600)
}
