//go:build !windows

package stack

import (
	"errors"
	"os"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSyncFileFallsBackWhenFullSyncUnsupported(t *testing.T) {
	tests := []struct {
		name        string
		syncErr     error
		unsupported func(error) bool
		wantPlain   int
		wantErr     bool
	}{
		{
			name:        "ENOTTY from a full sync falls back to plain fsync",
			syncErr:     &os.PathError{Op: "sync", Path: "state", Err: syscall.ENOTTY},
			unsupported: func(err error) bool { return errors.Is(err, syscall.ENOTTY) },
			wantPlain:   1,
		},
		{
			name:        "ENOTSUP from a full sync falls back to plain fsync",
			syncErr:     &os.PathError{Op: "sync", Path: "state", Err: syscall.ENOTSUP},
			unsupported: func(err error) bool { return errors.Is(err, syscall.ENOTSUP) },
			wantPlain:   1,
		},
		{
			name:        "other handled error does not fall back",
			syncErr:     &os.PathError{Op: "sync", Path: "state", Err: syscall.EIO},
			unsupported: func(error) bool { return false },
			wantPlain:   0,
			wantErr:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := os.CreateTemp(t.TempDir(), "state-*")
			require.NoError(t, err)
			t.Cleanup(func() { _ = f.Close() })

			fullCalls, plainCalls := 0, 0
			fullSync := func(*os.File) error { fullCalls++; return tt.syncErr }
			plainSync := func(*os.File) error { plainCalls++; return nil }

			err = syncFileWith(f, fullSync, plainSync, tt.unsupported)
			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, syscall.EIO)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, 1, fullCalls)
			assert.Equal(t, tt.wantPlain, plainCalls)
		})
	}
}
