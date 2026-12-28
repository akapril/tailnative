//go:build darwin || linux

package localfile

import (
	"errors"
	"os"
	"syscall"
)

func openNoFollow(path string, lock bool) (*os.File, error) {
	flags := syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if lock {
		flags |= os.O_CREATE | os.O_RDWR
	}
	file, err := os.OpenFile(path, flags, 0600)
	if err != nil || !lock {
		return file, err
	}
	err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err != nil {
		file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			err = ErrConflict
		}
		return nil, &os.PathError{Op: "lock", Path: path, Err: err}
	}
	return file, nil
}
