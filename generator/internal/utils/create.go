package utils

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func CreateFile(dir *os.Root, name string, data []byte) error {
	path := filepath.Join(dir.Name(), name)
	file, err := dir.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("write %s: %w", path, errors.Join(err, dir.Remove(name)))
	}
	return nil
}
