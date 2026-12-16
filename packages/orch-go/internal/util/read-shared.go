package util

import (
	"errors"
	"io"
)

// ReadShared reads the file at path as Node does: on Windows, a rename over the file may happen while it reads.
func ReadShared(path string) ([]byte, error) {
	file, err := openShared(path)
	if err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(file)
	closeErr := file.Close()
	if err := errors.Join(readErr, closeErr); err != nil {
		return nil, err
	}
	return data, nil
}
