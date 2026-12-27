//go:build !windows && !darwin

package stack

// fullSyncUnsupported reports whether a failed os.File.Sync should be retried
// with plain fsync(2). Other Unix systems sync with fsync(2) directly, so
// there is no stronger sync to fall back from.
func fullSyncUnsupported(error) bool {
	return false
}
