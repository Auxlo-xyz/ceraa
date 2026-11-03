//go:build linux

// Local patch in the ceraa vendor tree: upstream faze v0.5.0 defines
// fcntlLock in db.go on syscall.FcntlFlock, which is not in darwin's
// syscall package. Split out here; drop when upstream carries the fix.
package faze

import (
	"os"
	"syscall"
)

// fcntlLock takes or releases a whole-file POSIX record lock (non-blocking).
func fcntlLock(f *os.File, typ int16) error {
	ft := syscall.Flock_t{Type: typ, Whence: 0, Start: 0, Len: 0}
	return syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &ft)
}
