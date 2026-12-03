package generate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type output struct {
	name string
	data []byte
}

func writeOutputs(appDir *os.Root, outputs []output) (err error) {
	const outputName = "output"
	if err := appDir.Mkdir(outputName, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("create output directory: %w", err)
	}
	info, err := appDir.Lstat(outputName)
	if err != nil {
		return fmt.Errorf("check output directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", filepath.Join(appDir.Name(), outputName))
	}
	dir, err := appDir.OpenRoot(outputName)
	if err != nil {
		return fmt.Errorf("open output directory: %w", err)
	}
	defer func() { _ = dir.Close() }()

	const staging = ".adparo-stage"
	if err := dir.Mkdir(staging, 0o700); err != nil {
		return fmt.Errorf("create staging directory %s (another run may be active): %w",
			filepath.Join(dir.Name(), staging), err)
	}
	defer func() {
		if cleanupErr := dir.Remove(staging); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("remove output staging directory: %w", cleanupErr))
		}
	}()

	for _, file := range outputs {
		mode := fs.FileMode(0o644)
		existing, err := dir.Lstat(file.name)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return fmt.Errorf("check output %s: %w", file.name, err)
		case !existing.Mode().IsRegular():
			return fmt.Errorf("output %s is not a regular file", filepath.Join(dir.Name(), file.name))
		default:
			mode = existing.Mode().Perm()
		}

		path := filepath.Join(staging, file.name)
		staged, err := dir.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if err != nil {
			return fmt.Errorf("stage %s: %w", file.name, err)
		}
		defer func() {
			if cleanupErr := dir.Remove(path); cleanupErr != nil && !errors.Is(cleanupErr, fs.ErrNotExist) {
				err = errors.Join(err, fmt.Errorf("remove staged output %s: %w", path, cleanupErr))
			}
		}()

		_, writeErr := staged.Write(file.data)
		if writeErr == nil && existing != nil {
			writeErr = staged.Chmod(mode)
		}
		if err := errors.Join(writeErr, staged.Close()); err != nil {
			return fmt.Errorf("stage %s: %w", file.name, err)
		}
	}

	for i, file := range outputs {
		if err := dir.Rename(filepath.Join(staging, file.name), file.name); err != nil {
			if i > 0 {
				return fmt.Errorf("replaced %s, but could not replace %s: %w", outputs[0].name, file.name, err)
			}
			return fmt.Errorf("replace %s: %w", file.name, err)
		}
	}
	return nil
}
