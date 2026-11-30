package generate

import (
	"adparo/internal/career"
	"adparo/internal/cli"
	"adparo/internal/cv"
	"adparo/internal/pdf"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "generate",
		Aliases:      []string{"g"},
		Short:        "Generate a CV from career data",
		Long:         "Load career data, an application configuration, and a layout, then generate a CV in Markdown, PDF, or both.",
		SilenceUsage: true,
		RunE:         runGenerate,
	}

	cmd.Flags().StringP(
		"application",
		"a",
		"",
		"Application name under applications/",
	)
	cmd.Flags().StringP("template", "t", "", "CV section template filename under templates/")
	cmd.Flags().StringP("format", "f", "md", "Output format: md, pdf, or both")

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
	format, err := cmd.Flags().GetString("format")
	if err != nil {
		return err
	}
	switch format {
	case "md", "pdf", "both":
	default:
		return fmt.Errorf("invalid --format %q: use md, pdf, or both", format)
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

	type output struct {
		name string
		data []byte
	}
	outputs := make([]output, 0, 2)
	if format != "pdf" {
		outputs = append(outputs, output{name: "cv.md", data: []byte(markdown)})
	}
	if format != "md" {
		document, err := pdf.Render([]byte(markdown))
		if err != nil {
			return fmt.Errorf("render cv.pdf: %w", err)
		}
		outputs = append(outputs, output{name: "cv.pdf", data: document})
	}

	outputDir := filepath.Join(root, "applications", appName, "output")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	for _, output := range outputs {
		path := filepath.Join(outputDir, output.name)
		if err := os.WriteFile(path, output.data, 0o644); err != nil {
			return fmt.Errorf("write generated CV %s: %w", path, err)
		}
		cmd.Printf("Generated %s!\n", path)
	}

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
