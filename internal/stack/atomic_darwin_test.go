//go:build darwin

package stack

import (
	"os"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFullSyncUnsupported(t *testing.T) {
	for _, err := range []error{
		&os.PathError{Op: "sync", Err: syscall.ENOTTY},
		&os.PathError{Op: "sync", Err: syscall.ENOTSUP},
		&os.PathError{Op: "sync", Err: syscall.EINVAL},
	} {
		assert.True(t, fullSyncUnsupported(err), "%v", err)
	}
	assert.False(t, fullSyncUnsupported(&os.PathError{Op: "sync", Err: syscall.EIO}))
	assert.False(t, fullSyncUnsupported(nil))
}
