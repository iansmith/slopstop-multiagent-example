//go:build unix

package store

import (
	"os"
	"sync"

	"golang.org/x/sys/unix"
)

var (
	lockMutex sync.Mutex
	locks     = make(map[string]*os.File)
)

func lock(storePath string) error {
	lockPath := storePath + ".lock"

	// Create or open lock file
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}

	// Acquire flock
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
		f.Close()
		return err
	}

	lockMutex.Lock()
	locks[storePath] = f
	lockMutex.Unlock()

	return nil
}

func unlock(storePath string) error {
	lockMutex.Lock()
	f, ok := locks[storePath]
	if ok {
		delete(locks, storePath)
	}
	lockMutex.Unlock()

	if !ok {
		return nil
	}

	unix.Flock(int(f.Fd()), unix.LOCK_UN)
	f.Close()
	return nil
}
