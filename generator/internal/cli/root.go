package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"
)

func ResolveRoot(cmd *cobra.Command) (string, error) {
	root, err := cmd.Flags().GetString("root")
	if err != nil || root != "" {
		return root, err
	}

	start, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}
	return findRoot(start)
}

func findRoot(start string) (string, error) {
	for dir := start; ; dir = filepath.Dir(dir) {
		marker := filepath.Join(dir, "data", "profile.yml")
		info, err := os.Stat(marker)
		switch {
		case err == nil && info.Mode().IsRegular():
			return dir, nil
		case err == nil, errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR), errors.Is(err, syscall.ELOOP):
		default:
			return "", fmt.Errorf("check project marker %q: %w", marker, err)
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}

	return "", fmt.Errorf(
		"no adparo project found from %q: expected data/profile.yml here or in a parent directory; use --root to specify the project",
		start,
	)
}
