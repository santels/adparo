package cli

import (
	"os"
	"strings"
	"testing"
)

func TestCheckProjectFormat(t *testing.T) {
	for _, test := range []struct {
		name    string
		content string
		missing bool
		wantErr string
	}{
		{name: "missing marker", missing: true},
		{name: "matching version", content: "1.0.0\n"},
		{name: "different patch", content: "1.0.19\n"},
		{name: "newer minor", content: "1.10.0\n", wantErr: "unsupported project format 1.10.0"},
		{name: "different major", content: "2.0.0\n", wantErr: "unsupported project format 2.0.0"},
		{name: "empty marker", wantErr: "invalid project format"},
		{name: "leading zero", content: "1.00.0", wantErr: "invalid project format"},
		{name: "prerelease", content: "1.0.0-rc.1", wantErr: "invalid project format"},
		{name: "build metadata", content: "1.0.0+local", wantErr: "invalid project format"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			dir, err := os.OpenRoot(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = dir.Close() }()
			if !test.missing {
				if err := dir.WriteFile(ProjectFormatFile, []byte(test.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			err = CheckProjectFormat(dir)
			if test.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("error = %v, want %q", err, test.wantErr)
			}
		})
	}
}
