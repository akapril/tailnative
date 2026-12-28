package localfile

import (
	"os"
	"syscall"
)

func openNoFollow(path string, lock bool) (*os.File, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	access := uint32(syscall.GENERIC_READ)
	share := uint32(syscall.FILE_SHARE_READ | syscall.FILE_SHARE_WRITE | syscall.FILE_SHARE_DELETE)
	mode := uint32(syscall.OPEN_EXISTING)
	if lock {
		access |= syscall.GENERIC_WRITE
		share = 0 // Closing this handle releases the exclusive lock.
		mode = syscall.OPEN_ALWAYS
	}
	handle, err := syscall.CreateFile(name, access, share, nil, mode, syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		if lock && err == syscall.Errno(32) { // ERROR_SHARING_VIOLATION
			err = ErrConflict
		}
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(handle), path), nil
}
