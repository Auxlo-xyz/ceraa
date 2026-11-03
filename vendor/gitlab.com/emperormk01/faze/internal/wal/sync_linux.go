//go:build linux

// Local patch in the ceraa vendor tree: upstream faze v0.5.0 defines
// fdatasync in wal.go directly on syscall.Fdatasync, which is linux-only.
// Split out here so darwin builds; drop when upstream carries the fix.
package wal

import (
	"os"
	"syscall"
)

func fdatasync(f *os.File) error {
	return syscall.Fdatasync(int(f.Fd()))
}
