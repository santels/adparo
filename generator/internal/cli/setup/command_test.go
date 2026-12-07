package setup

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestInitGit(t *testing.T) {
	for _, parentRepo := range []bool{false, true} {
		name := "new repository"
		if parentRepo {
			name = "existing parent repository"
		}
		t.Run(name, func(t *testing.T) {
			parent := t.TempDir()
			dir := filepath.Join(parent, "project")
			if parentRepo {
				git := exec.Command("git", "init", parent)
				if out, err := git.CombinedOutput(); err != nil {
					t.Fatalf("git init: %s: %v", out, err)
				}
			}
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				root := &cobra.Command{Use: "adparo", SilenceErrors: true}
				root.PersistentFlags().String("root", dir, "")
				root.AddCommand(NewCommand())
				root.SetArgs([]string{"init"})
				if err := root.Execute(); err != nil {
					t.Fatal(err)
				}
			}
			git := exec.Command("git", "rev-parse", "--show-toplevel")
			git.Dir = dir
			out, err := git.Output()
			if err != nil {
				t.Fatal(err)
			}
			want := dir
			if parentRepo {
				want = parent
			}
			if got := strings.TrimSpace(string(out)); got != want {
				t.Fatalf("repository root = %q, want %q", got, want)
			}
		})
	}
}

func TestInitSkipGit(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	root := &cobra.Command{Use: "adparo", SilenceErrors: true}
	root.PersistentFlags().String("root", dir, "")
	root.AddCommand(NewCommand())
	root.SetArgs([]string{"init", "--skip-git"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); !os.IsNotExist(err) {
		t.Fatalf("unexpected .git: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "data", "profile.yml")); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, ".adparorc")); err != nil || string(got) != "1.0.0\n" {
		t.Fatalf(".adparorc = %q, %v; want 1.0.0 followed by a newline", got, err)
	}
}
