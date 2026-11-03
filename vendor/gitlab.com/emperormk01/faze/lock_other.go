//go:build !linux

// Local patch in the ceraa vendor tree, see lock_linux.go. darwin has no
// syscall.FcntlFlock, so use flock(), which is what the Go runtime's own
// file locking falls back to on darwin.
package faze

import (
	"os"
	"syscall"
)

// fcntlLock takes or releases a whole-file lock (non-blocking).
func fcntlLock(f *os.File, typ int16) error {
	switch typ {
	case syscall.F_UNLCK:
		return syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	default:
		return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	}
}
