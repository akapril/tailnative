// Package localfile stores a small document verbatim in a trusted local
// directory. Writers coordinate using an OS lock on .<name>.lock. Leave that
// empty file in place: closing the handle or exiting the process releases it.
//
// Only cooperating writers are serialized. A different editor can still race
// the final check and replacement. Use one path per document on a local disk.
// First creation requires hard links. Replacement relies on same-directory
// rename semantics (Go does not promise atomic rename on Windows). Neither
// operation guarantees recovery after power loss.
package localfile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ErrConflict means the document changed or another writer holds its lock.
// Reload before retrying to avoid overwriting another user's changes.
var ErrConflict = errors.New("document changed or is being saved")

var errNotRegular = errors.New("expected a regular file, not a link or special file")

// File tracks the last version read or saved. Use one instance serially.
type File struct {
	path string
	info os.FileInfo
	data []byte
}

// Read returns nil data for a missing file and non-nil data for an empty one.
// It never creates the document or its parent directories.
func Read(path string) (*File, []byte, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, nil, err
	}
	version, err := snapshot(path)
	if err != nil {
		return nil, nil, err
	}
	return version, bytes.Clone(version.data), nil
}

// Check the opened object as well as the directory entry. A path may have
// changed between Lstat and open, and a lock file may already exist.
func openRegular(path string, lock bool) (*os.File, os.FileInfo, error) {
	file, err := openNoFollow(path, lock)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = fmt.Errorf("%s: %w", path, errNotRegular)
	}
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	return file, info, nil
}

func snapshot(path string) (*File, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return &File{path: path}, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w", path, errNotRegular)
	}
	in, info, err := openRegular(path, false)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	data, err := io.ReadAll(in)
	if err != nil {
		return nil, err
	}
	return &File{path: path, info: info, data: data}, nil
}

func (f *File) matches(other *File) bool {
	if f.info == nil || other.info == nil {
		return f.info == nil && other.info == nil
	}
	return os.SameFile(f.info, other.info) &&
		f.info.ModTime().Equal(other.info.ModTime()) && bytes.Equal(f.data, other.data)
}

// Save stages a private copy and checks the version under the writer lock
// immediately before publishing. Failed saves never truncate the document.
func (f *File) Save(data []byte) error {
	dir, name := filepath.Split(f.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tailnative-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	// Capture the actual file ID and final write time after closing the writer.
	next, err := snapshot(tmp.Name())
	if err != nil {
		return err
	}
	if next.info == nil || !bytes.Equal(next.data, data) {
		return fmt.Errorf("%s: staged document changed", tmp.Name())
	}
	lock, _, err := openRegular(filepath.Join(dir, "."+name+".lock"), true)
	if err != nil {
		return err
	}
	defer lock.Close()

	current, err := snapshot(f.path)
	if err != nil && !errors.Is(err, errNotRegular) && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err != nil || !f.matches(current) {
		return fmt.Errorf("%s: %w", f.path, ErrConflict)
	}
	if f.info == nil {
		// A hard link is create-only, even if a non-cooperating writer races us.
		err = os.Link(tmp.Name(), f.path)
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%s: %w", f.path, ErrConflict)
		}
	} else {
		err = os.Rename(tmp.Name(), f.path)
	}
	if err != nil {
		return err
	}
	f.info, f.data = next.info, next.data
	return nil
}
