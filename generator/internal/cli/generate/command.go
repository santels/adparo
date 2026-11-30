package generate

import (
	"adparo/internal/career"
	"adparo/internal/cv"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate a CV from career data",
		Long:  "Load career data and application configuration, then generate a CV in Markdown format.",
		RunE:  runGenerate,
	}

	cmd.Flags().StringP(
		"application",
		"a",
		"",
		"Application directory",
	)

	if err := cmd.MarkFlagRequired("application"); err != nil {
		panic(err)
	}

	return cmd
}

func runGenerate(cmd *cobra.Command, args []string) error {
	appPath, err := cmd.Flags().GetString("application")
	if err != nil {
		return err
	}

	data, err := career.LoadData("..")
	if err != nil {
		return err
	}

	if errs := career.Validate(data); len(errs) > 0 {
		for _, validationErr := range errs {
			cmd.PrintErrf("ERROR: %s\n", validationErr)
		}

		return fmt.Errorf("career data validation failed")
	}

	applicationPath := filepath.Join(appPath, "cv.yml")

	app, err := cv.LoadApplication("..", applicationPath)
	if err != nil {
		return err
	}

	templatePath := filepath.Join(
		"templates",
		app.Template+".yml",
	)

	tmpl, err := cv.LoadTemplate("..", templatePath)
	if err != nil {
		return err
	}

	view, err := cv.BuildView(data, app, tmpl)
	if err != nil {
		return err
	}

	markdown, err := cv.RenderMarkdown(view)
	if err != nil {
		return err
	}

	outputPath := filepath.Join("..", appPath, "output", "cv.md")

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	if err := os.WriteFile(outputPath, []byte(markdown), 0o644); err != nil {
		return fmt.Errorf("write generated CV: %w", err)
	}

	cmd.Printf("Generated %s!\n", outputPath)

	return nil
}
