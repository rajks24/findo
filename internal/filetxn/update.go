package filetxn

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// Update serializes findo writers and publishes the complete file with an atomic rename.
func Update[T any](path string, load func(string) (T, error), change func(*T) (bool, error), encode func(io.Writer, T) error) error {
	if _, err := os.Lstat(path); err == nil {
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
		path = resolved
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	for {
		err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX)
		if !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if err != nil {
		return err
	}
	value, err := load(path)
	if err != nil {
		return err
	}
	changed, err := change(&value)
	if err != nil || !changed {
		return err
	}
	return writeFile(path, func(w io.Writer) error { return encode(w, value) }, os.Rename)
}

// Create publishes a complete, private file and fails if the destination exists.
func Create(path string, encode func(io.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return writeFile(path, encode, os.Link)
}

func writeFile(path string, encode func(io.Writer) error, publish func(string, string) error) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".findo-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = encode(file)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return publish(file.Name(), path)
}
