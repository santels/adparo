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
		Short:        "Create an application or render its CV",
		SilenceUsage: true,
	}

	render := &cobra.Command{
		Use:          "cv <name>",
		Short:        "Render an application's CV in Markdown, PDF, or both",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE:         runGenerate,
	}
	render.Flags().StringP("template", "t", "", "CV section template filename under templates/")
	render.Flags().StringP("format", "f", "md", "Output format: md, pdf, or both")

	cmd.AddCommand(render, &cobra.Command{
		Use:          "application <name>",
		Aliases:      []string{"app"},
		Short:        "Create an editable application configuration",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE:         runCreateApplication,
	})
	return cmd
}

func runCreateApplication(cmd *cobra.Command, args []string) error {
	root, err := cli.ResolveRoot(cmd)
	if err != nil {
		return err
	}
	path, err := cv.CreateApplication(root, args[0])
	if err != nil {
		return err
	}
	cmd.Printf("Created %s\n", path)
	return nil
}

func runGenerate(cmd *cobra.Command, args []string) error {
	root, err := cli.ResolveRoot(cmd)
	if err != nil {
		return err
	}

	appName := args[0]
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

	appDir, err := cv.OpenApplication(root, appName)
	if err != nil {
		return err
	}
	defer func() { _ = appDir.Close() }()

	app, err := cv.LoadApplication(appDir)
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

	if err := writeOutputs(appDir, outputs); err != nil {
		return err
	}
	for _, output := range outputs {
		cmd.Printf("Generated %s!\n", filepath.Join(appDir.Name(), "output", output.name))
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
	defer func() { _ = templates.Close() }()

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
