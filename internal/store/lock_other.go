//go:build !unix

package store

import "errors"

func lock(storePath string) error {
	return errors.New("file locking is not supported on this platform")
}

func unlock(storePath string) error {
	return nil
}
