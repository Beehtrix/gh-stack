package stack

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ReadStateFile reads a complete state file, allowing WriteAtomic to replace it
// while the read is in progress. On Windows, its handle permits delete sharing.
func ReadStateFile(path string) ([]byte, error) {
	return readStateFile(path)
}

// WriteAtomic publishes data at path using a fully written temporary file in
// the same directory. It preserves an existing regular file's permissions and
// uses 0644 for a new file. The parent directory must already exist.
// It does not acquire locks; callers must serialize mutations.
func WriteAtomic(path string, data []byte) error {
	return writeFileAtomic(path, data, 0644, true)
}

// syncFile flushes f to storage. When the filesystem cannot do the full sync
// that os.File.Sync asks for, and the platform reports that case through
// fullSyncUnsupported, plain fsync(2) is used instead.
func syncFile(f *os.File) error {
	return syncFileWith(f, func(f *os.File) error { return f.Sync() }, fsyncFile, fullSyncUnsupported)
}

// syncFileWith is syncFile with the two sync calls and the fallback check
// passed in, so tests can exercise the fallback on every platform.
func syncFileWith(f *os.File, fullSync, plainSync func(*os.File) error, unsupported func(error) bool) error {
	err := fullSync(f)
	if err == nil || !unsupported(err) {
		return err
	}
	if fallbackErr := plainSync(f); fallbackErr != nil {
		return errors.Join(err, fallbackErr)
	}
	return nil
}

// writeFileAtomic publishes a fully written sibling of path. When replace is
// false, an existing destination is never overwritten, even on a racing create.
func writeFileAtomic(path string, data []byte, mode os.FileMode, replace bool) (err error) {
	if replace {
		info, statErr := os.Lstat(path)
		switch {
		case statErr == nil:
			if !info.Mode().IsRegular() {
				return fmt.Errorf("cannot replace non-regular file %q", path)
			}
			mode = info.Mode().Perm()
		case !errors.Is(statErr, os.ErrNotExist):
			return statErr
		}
	}

	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	temp := f.Name()
	closed := false
	defer func() {
		if !closed {
			err = errors.Join(err, f.Close())
		}
		if removeErr := os.Remove(temp); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("removing temporary file: %w", removeErr))
		}
	}()

	if err := f.Chmod(mode); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := syncFile(f); err != nil {
		return err
	}
	closed = true
	if err := f.Close(); err != nil {
		return err
	}
	if err := publishFile(temp, path, replace); err != nil {
		return err
	}
	return syncDirectory(filepath.Dir(path))
}
