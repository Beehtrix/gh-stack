//go:build !windows

package stack

import (
	"errors"
	"os"
	"syscall"
)

func readStateFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func publishFile(temp, path string, replace bool) error {
	if replace {
		return os.Rename(temp, path)
	}
	// Linking publishes a complete file without replacing an existing backup.
	// The temporary name is removed by writeFileAtomic.
	return os.Link(temp, path)
}

func syncDirectory(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(syncFile(f), f.Close())
}

// fsyncFile flushes f with plain fsync(2), without the stronger sync that
// os.File.Sync may issue on some systems (F_FULLFSYNC on darwin).
func fsyncFile(f *os.File) error {
	if err := syscall.Fsync(int(f.Fd())); err != nil {
		return &os.PathError{Op: "fsync", Path: f.Name(), Err: err}
	}
	return nil
}
