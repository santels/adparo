package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestResolveRootPrefersExplicitFlag(t *testing.T) {
	project := t.TempDir()
	writeProjectMarker(t, project)
	t.Chdir(project)
	override := t.TempDir()
	writeProjectMarker(t, override)

	root := &cobra.Command{Use: "adparo"}
	root.PersistentFlags().String("root", "", "")
	root.AddCommand(&cobra.Command{
		Use: "resolve",
		RunE: func(cmd *cobra.Command, _ []string) error {
			got, err := ResolveRoot(cmd)
			if err == nil && got != override {
				t.Errorf("root = %q, want %q", got, override)
			}
			return err
		},
	})
	root.SetArgs([]string{"resolve", "--root", override})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestFindRootUsesNearestProject(t *testing.T) {
	outer := t.TempDir()
	inner := filepath.Join(outer, "inner")
	start := filepath.Join(inner, "applications", "sample")
	for _, project := range []string{outer, inner} {
		writeProjectMarker(t, project)
	}
	if err := os.MkdirAll(start, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(start, "data"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := findRoot(start)
	if err != nil {
		t.Fatal(err)
	}
	if got != inner {
		t.Errorf("root = %q, want %q", got, inner)
	}
}

func TestFindRootSkipsSymlinkLoop(t *testing.T) {
	outer := t.TempDir()
	writeProjectMarker(t, outer)
	inner := filepath.Join(outer, "inner")
	data := filepath.Join(inner, "data")
	if err := os.MkdirAll(data, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("profile.yml", filepath.Join(data, "profile.yml")); err != nil {
		t.Skipf("could not create symlink: %v", err)
	}

	got, err := findRoot(inner)
	if err != nil {
		t.Fatal(err)
	}
	if got != outer {
		t.Errorf("root = %q, want %q", got, outer)
	}
}

func TestFindRootReportsMissingProject(t *testing.T) {
	_, err := findRoot(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "--root") {
		t.Fatalf("error = %v, want a missing project error that mentions --root", err)
	}
}

func writeProjectMarker(t *testing.T, project string) {
	t.Helper()
	data := filepath.Join(project, "data")
	if err := os.MkdirAll(data, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "profile.yml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
}
