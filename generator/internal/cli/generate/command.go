package generate

import (
	"adparo/internal/career"
	"adparo/internal/cli"
	"adparo/internal/cv"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "generate",
		Aliases: []string{"g"},
		Short:   "Generate a CV from career data",
		Long:    "Load career data, an application configuration, and a layout, then generate a CV in Markdown format.",
		RunE:    runGenerate,
	}

	cmd.Flags().StringP(
		"application",
		"a",
		"",
		"Application name under applications/",
	)
	cmd.Flags().StringP("template", "t", "", "Markdown section template filename under templates/")

	if err := cmd.MarkFlagRequired("application"); err != nil {
		panic(err)
	}

	return cmd
}

func runGenerate(cmd *cobra.Command, args []string) error {
	root, err := cli.ResolveRoot(cmd)
	if err != nil {
		return err
	}

	appName, err := cmd.Flags().GetString("application")
	if err != nil {
		return err
	}
	templateName, err := cmd.Flags().GetString("template")
	if err != nil {
		return err
	}
	if templateName == "" && cmd.Flags().Changed("template") {
		return fmt.Errorf("--template requires a filename from templates/")
	}

	data, err := career.LoadData(root)
	if err != nil {
		return err
	}

	if errs := career.Validate(data); len(errs) > 0 {
		for _, validationErr := range errs {
			cmd.PrintErrf("ERROR: %s\n", validationErr)
		}

		return fmt.Errorf("career data validation failed")
	}

	app, err := cv.LoadApplication(root, appName)
	if err != nil {
		return err
	}

	appErrs, appWarnings := cv.ValidateApplication(data, app)

	if strings.TrimSpace(app.Layout) == "" {
		for _, validationErr := range appErrs {
			cmd.PrintErrf("ERROR: application %s: %s\n", appName, validationErr)
		}

		return fmt.Errorf("application validation failed with %d error(s)", len(appErrs))
	}

	layout, err := cv.LoadLayout(root, app.Layout)
	if err != nil {
		return err
	}

	layoutErrs, layoutWarnings := cv.ValidateLayout(data, layout)

	warnings := append(append([]string{}, layoutWarnings...), appWarnings...)
	for _, warning := range warnings {
		cmd.PrintErrf("WARNING: %s\n", warning)
	}

	errs := append(append([]string{}, layoutErrs...), appErrs...)
	if len(errs) > 0 {
		for _, validationErr := range errs {
			cmd.PrintErrf("ERROR: application %s: %s\n", appName, validationErr)
		}

		return fmt.Errorf("application validation failed with %d error(s)", len(errs))
	}

	view, err := cv.BuildView(data, app, layout)
	if err != nil {
		return err
	}

	markdown, err := renderMarkdown(root, templateName, view)
	if err != nil {
		return err
	}

	outputPath := filepath.Join(root, "applications", appName, "output", "cv.md")

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	if err := os.WriteFile(outputPath, []byte(markdown), 0o644); err != nil {
		return fmt.Errorf("write generated CV: %w", err)
	}

	cmd.Printf("Generated %s!\n", outputPath)

	return nil
}

func renderMarkdown(root, name string, view cv.View) (string, error) {
	if name == "" {
		return cv.RenderMarkdown(view)
	}
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		return "", fmt.Errorf("invalid template filename %q: use a filename from templates/", name)
	}

	dir := filepath.Join(root, "templates")
	templates, err := os.OpenRoot(dir)
	if err != nil {
		return "", fmt.Errorf("open templates directory %q: %w", dir, err)
	}
	defer templates.Close()

	path := filepath.Join(dir, name)
	source, err := templates.ReadFile(name)
	if err != nil {
		return "", fmt.Errorf("read template %q: %w", path, err)
	}

	markdown, err := cv.RenderMarkdownWithTemplate(view, string(source))
	if err != nil {
		return "", fmt.Errorf("template %q: %w", path, err)
	}
	return markdown, nil
}
