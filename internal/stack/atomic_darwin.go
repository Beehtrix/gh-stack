//go:build darwin

package stack

import (
	"errors"
	"syscall"
)

// fullSyncUnsupported reports whether err from os.File.Sync means the
// filesystem cannot do the full sync it requested, so plain fsync(2) should be
// tried instead. On darwin os.File.Sync issues F_FULLFSYNC and falls back to
// fsync only on ENOTSUP; filesystems such as virtio-fs answer F_FULLFSYNC with
// ENOTTY, and some others with EINVAL.
func fullSyncUnsupported(err error) bool {
	return errors.Is(err, syscall.ENOTTY) || errors.Is(err, syscall.ENOTSUP) || errors.Is(err, syscall.EINVAL)
}
