package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	ProjectFormatFile      = ".adparorc"
	UnmarkedProjectFormat  = "1.0.0"
	SupportedProjectFormat = "1.0.0"
)

var stableVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func CheckProjectFormat(root *os.Root) error {
	path := filepath.Join(root.Name(), ProjectFormatFile)
	version := UnmarkedProjectFormat
	info, err := root.Lstat(ProjectFormatFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("check %q: %w", path, err)
	case !info.Mode().IsRegular():
		return fmt.Errorf("invalid project format marker %q: expected a regular file", path)
	default:
		content, err := root.ReadFile(ProjectFormatFile)
		if err != nil {
			return fmt.Errorf("read %q: %w", path, err)
		}
		version = strings.TrimSpace(string(content))
	}

	parts := stableVersion.FindStringSubmatch(version)
	if parts == nil {
		return fmt.Errorf("invalid project format in %q: expected MAJOR.MINOR.PATCH, for example 1.0.0", path)
	}
	supported := strings.Split(SupportedProjectFormat, ".")
	major, minor := parts[1], parts[2]
	newerMinor := cmp.Or(cmp.Compare(len(minor), len(supported[1])), strings.Compare(minor, supported[1])) > 0
	if major != supported[0] || newerMinor {
		return fmt.Errorf(
			"unsupported project format %s in %q: this CLI supports major %s with minor %s or lower (any patch); use an adparo release that supports this project",
			version, path, supported[0], supported[1],
		)
	}
	return nil
}
