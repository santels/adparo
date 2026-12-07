package setup

import (
	"adparo/internal/cli"
	"adparo/internal/utils"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

//go:embed schemas/*.schema.json
var schemas embed.FS

var starterFiles = []struct {
	path    string
	content string
}{
	{"data/profile.yml", `profile:
  name: Your Name
  headline: Your Professional Headline
  summaries:
    balanced: Write a short summary of your experience here.
`},
	{"data/experience.yml", "employers: []\n"},
	{"data/responsibilities.yml", "responsibilities: []\n"},
	{"data/projects.yml", "projects: []\n"},
	{"data/achievements.yml", "achievements: []\n"},
	{"data/skills.yml", "skills: []\n"},
	{"data/education.yml", "education: []\n"},
	{"data/certifications.yml", "certifications: []\n"},
	{"layouts/default.yml", "name: Default CV\nsummary_variant: balanced\nsections:\n  - header\n  - summary\n  - skills\n  - experience\n  - projects\n  - education\n  - certifications\n"},
}

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "init",
		Short:        "Create starter YAML in the current directory",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE:         runInit,
	}
	cmd.Flags().Bool("skip-git", false, "Skip Git repository initialization")
	return cmd
}

func runInit(cmd *cobra.Command, _ []string) error {
	path, err := cmd.Flags().GetString("root")
	if err != nil {
		return err
	}
	if path == "" {
		path = "."
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return fmt.Errorf("open init directory: %w", err)
	}
	defer func() { _ = root.Close() }()

	if err := cli.CheckProjectFormat(root); err != nil {
		return err
	}

	skipGit, err := cmd.Flags().GetBool("skip-git")
	if err != nil {
		return err
	}
	if !skipGit {
		if err := initGit(cmd, path); err != nil {
			return err
		}
	}

	for _, name := range []string{"data", "layouts", "applications", "schemas"} {
		if err := root.Mkdir(name, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("create directory %s: %w", name, err)
		}
		info, err := root.Lstat(name)
		if err != nil {
			return fmt.Errorf("check directory %s: %w", name, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", filepath.Join(root.Name(), name))
		}
	}

	entries, err := schemas.ReadDir("schemas")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := "schemas/" + entry.Name()
		content, err := schemas.ReadFile(name)
		if err != nil {
			return err
		}
		if err := writeStarter(cmd, root, name, content); err != nil {
			return err
		}
	}

	for _, file := range starterFiles {
		schema := strings.TrimSuffix(filepath.Base(file.path), ".yml")
		if file.path == "layouts/default.yml" {
			schema = "layout"
		}
		directive := "# yaml-language-server: $schema=../schemas/" + schema + ".schema.json\n"
		if err := writeStarter(cmd, root, file.path, []byte(directive+file.content)); err != nil {
			return err
		}
	}
	if err := writeStarter(cmd, root, cli.ProjectFormatFile, []byte(cli.UnmarkedProjectFormat+"\n")); err != nil {
		return err
	}
	cmd.Println("Edit data/profile.yml to start your CV. You can also use the agent skill `import-career-data` to import your career data from a source.")
	return nil
}

func initGit(cmd *cobra.Command, path string) error {
	check := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	check.Dir = path
	output, err := check.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 128 || !strings.Contains(string(exitErr.Stderr), "not a git repository") {
			return fmt.Errorf("check git repository: %w", err)
		}
		init := exec.Command("git", "init")
		init.Dir = path
		result, err := init.CombinedOutput()
		if err != nil {
			return fmt.Errorf("initialize git repository: %s: %w", strings.TrimSpace(string(result)), err)
		}
		cmd.Println("Initialized Git repository")
	} else if strings.TrimSpace(string(output)) != "true" {
		return fmt.Errorf("init directory is not a Git working tree")
	}

	return nil
}

func writeStarter(cmd *cobra.Command, root *os.Root, path string, content []byte) error {
	err := utils.CreateFile(root, path, content)
	if errors.Is(err, fs.ErrExist) {
		cmd.Printf("Skipped %s (already exists)\n", path)
		return nil
	}
	if err != nil {
		return err
	}
	cmd.Printf("Created %s\n", path)
	return nil
}
