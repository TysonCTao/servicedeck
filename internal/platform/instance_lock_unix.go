//go:build darwin || linux

package platform

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

const instanceLockFileName = "instance.lock"

var (
	instanceLockMu   sync.Mutex
	instanceLockFile *os.File
)

// AcquireInstanceLock takes an exclusive, non-blocking lock on
// <dir>/instance.lock and reports whether another instance already owns it.
// The lock lives in the data directory that every instance resolves to, so it
// also protects the state file from two processes writing it at once. Any
// failure other than "already locked" is treated as "no other instance", for
// the same reason as the Windows mutex: a broken primitive must never block
// startup.
func AcquireInstanceLock(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return false
	}
	if err := os.MkdirAll(dir, DataDirMode); err != nil {
		return false
	}

	file, err := os.OpenFile(filepath.Join(dir, instanceLockFileName), os.O_CREATE|os.O_RDWR, DataFileMode)
	if err != nil {
		return false
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		return err == syscall.EWOULDBLOCK || err == syscall.EAGAIN
	}

	instanceLockMu.Lock()
	instanceLockFile = file
	instanceLockMu.Unlock()
	return false
}

// ReleaseInstanceLock releases the lock file handle held by
// AcquireInstanceLock. It is safe to call when no lock is held.
func ReleaseInstanceLock() {
	instanceLockMu.Lock()
	file := instanceLockFile
	instanceLockFile = nil
	instanceLockMu.Unlock()
	if file == nil {
		return
	}
	_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
	_ = file.Close()
}
