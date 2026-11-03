//go:build !linux

// Local patch in the ceraa vendor tree, see sync_linux.go. darwin has no
// syscall.Fdatasync, so fall back to a full fsync; the extra metadata
// flush only costs a little latency.
package wal

import "os"

func fdatasync(f *os.File) error {
	return f.Sync()
}
