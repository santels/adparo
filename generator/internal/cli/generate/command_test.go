package generate

import (
	"adparo/internal/cli/setup"
	"adparo/internal/cli/validate"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestStarterProjectWorkflow(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) error {
		root := &cobra.Command{Use: "adparo", SilenceErrors: true}
		root.PersistentFlags().String("root", dir, "")
		root.AddCommand(setup.NewCommand(), NewCommand(), validate.NewCommand())
		root.SetArgs(args)
		return root.Execute()
	}

	if err := run("init"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "data", "profile.yml"), `profile:
  name: Casey Example
  headline: Software Engineer
  summaries:
    balanced: A sample summary.
`)
	if err := run("init"); err != nil {
		t.Fatal(err)
	}
	if err := run("generate", "application", "first-cv"); err != nil {
		t.Fatal(err)
	}
	appDir := filepath.Join(dir, "applications", "first-cv")
	output := filepath.Join(appDir, "output", "cv.md")
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("application scaffolding should not create a CV; stat error: %v", err)
	}
	appFile := filepath.Join(appDir, "cv.yml")
	writeFile(t, appFile, "layout: default\nsummary_variant: balanced\n")
	if err := run("generate", "application", "first-cv"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate application error = %v", err)
	}
	app, err := os.ReadFile(appFile)
	if err != nil || !strings.Contains(string(app), "summary_variant: balanced") {
		t.Fatalf("existing application changed: %q, %v", app, err)
	}
	if err := run("validate"); err != nil {
		t.Fatal(err)
	}
	if err := run("generate", "cv", "first-cv"); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(output)
	if err != nil || !strings.Contains(string(content), "Casey Example") {
		t.Fatalf("rendered CV missing the edited profile: %q, %v", content, err)
	}
}

func TestGenerateRejectsEmptyTemplateFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	root := &cobra.Command{Use: "adparo"}
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.PersistentFlags().String("root", t.TempDir(), "")
	root.AddCommand(NewCommand())
	root.SetArgs([]string{"generate", "cv", "sample", "--template="})

	err := root.Execute()
	if err == nil || !strings.Contains(err.Error(), "--template requires a filename") {
		t.Fatalf("error = %v, want an error explaining that --template requires a filename", err)
	}
	if got := stderr.String(); got != "Error: "+err.Error()+"\n" {
		t.Errorf("stderr = %q, want only the error message", got)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want no output", stdout.String())
	}
}

func TestGenerateOutputFormats(t *testing.T) {
	for _, tt := range []struct {
		name    string
		format  []string
		wantMD  bool
		wantPDF bool
	}{
		{name: "default", wantMD: true},
		{name: "pdf", format: []string{"--format", "pdf"}, wantPDF: true},
		{name: "both", format: []string{"--format", "both"}, wantMD: true, wantPDF: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := sampleProject(t)
			template := "{{define \"header\"}}# Custom CV\n\n[Work samples](example.com/work)\n\n{{end}}"
			writeFile(t, filepath.Join(dir, "templates", "custom.tmpl"), template)
			if err := runSample(dir, append(tt.format, "--template", "custom.tmpl")...); err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(dir, "applications", "sample", "output")
			for _, file := range []struct {
				name   string
				want   bool
				marker string
			}{
				{name: "cv.md", want: tt.wantMD, marker: "# Custom CV\n\n[Work samples](example.com/work)"},
				{name: "cv.pdf", want: tt.wantPDF, marker: "/URI (https://example.com/work)"},
			} {
				data, err := os.ReadFile(filepath.Join(output, file.name))
				if !file.want {
					if !os.IsNotExist(err) {
						t.Errorf("read %s: got %v, want file to be absent", file.name, err)
					}
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Contains(data, []byte(file.marker)) {
					t.Errorf("%s did not use the custom template", file.name)
				}
			}
		})
	}
}

func TestGenerateBothPreservesOutputsWhenPDFRenderingFails(t *testing.T) {
	dir := sampleProject(t)
	output := filepath.Join(dir, "applications", "sample", "output")
	if err := os.Mkdir(output, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"cv.md", "cv.pdf"} {
		writeFile(t, filepath.Join(output, file), "original "+file)
	}
	writeFile(t, filepath.Join(dir, "templates", "unsupported.tmpl"),
		"{{define \"header\"}}![Photo](photo.png)\n\n{{end}}")

	err := runSample(dir, "--format", "both", "--template", "unsupported.tmpl")
	if err == nil || !strings.Contains(err.Error(), "unsupported Markdown in PDF: Image") {
		t.Fatalf("generate error = %v, want unsupported image error", err)
	}
	for _, file := range []string{"cv.md", "cv.pdf"} {
		data, err := os.ReadFile(filepath.Join(output, file))
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "original "+file {
			t.Errorf("%s changed after the PDF rendering failed", file)
		}
	}
}

func TestGenerateBothPreservesMarkdownWhenPDFDestinationIsInvalid(t *testing.T) {
	dir := sampleProject(t)
	output := filepath.Join(dir, "applications", "sample", "output")
	if err := os.MkdirAll(filepath.Join(output, "cv.pdf"), 0o755); err != nil {
		t.Fatal(err)
	}
	mdPath := filepath.Join(output, "cv.md")
	writeFile(t, mdPath, "previous Markdown")

	err := runSample(dir, "--format", "both")
	if err == nil || !strings.Contains(err.Error(), "cv.pdf") {
		t.Fatalf("generate error = %v, want invalid PDF destination error", err)
	}
	got, err := os.ReadFile(mdPath)
	if err != nil || string(got) != "previous Markdown" {
		t.Fatalf("Markdown = %q, %v; want previous Markdown", got, err)
	}
	if err := os.Remove(filepath.Join(output, "cv.pdf")); err != nil {
		t.Fatal(err)
	}
	if err := runSample(dir, "--format", "both"); err != nil {
		t.Fatalf("retry: %v", err)
	}
}

func TestGenerateRejectsSymlinkedOutputDirectory(t *testing.T) {
	dir := sampleProject(t)
	outside := t.TempDir()
	link := filepath.Join(dir, "applications", "sample", "output")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("could not create symlink: %v", err)
	}
	if err := runSample(dir); err == nil {
		t.Fatal("generate succeeded with a symlinked output directory")
	}
	files, err := os.ReadDir(outside)
	if err != nil || len(files) != 0 {
		t.Fatalf("outside output = %v, %v; want no files", files, err)
	}
}

func TestGenerateRendersPlainTextInBothFormats(t *testing.T) {
	dir := sampleProject(t)
	profile := filepath.Join(dir, "data", "profile.yml")
	data, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, profile, strings.Replace(string(data), "headline: Lead Software Engineer",
		`headline: 'Engineer <Platform> &lt; [R&D]'`, 1))

	if err := runSample(dir, "--format", "both"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "applications", "sample", "output", "cv.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got, []byte(`**Engineer \<Platform\> &amp;lt; \[R&D\]**`)) {
		t.Errorf("Markdown headline not escaped: %s", got)
	}
}

func sampleProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join("..", "..", "..", "..")
	for _, name := range []string{"data", "layouts"} {
		if err := os.CopyFS(filepath.Join(dir, name), os.DirFS(filepath.Join(source, name))); err != nil {
			t.Fatal(err)
		}
	}
	appDir := filepath.Join(dir, "applications", "sample")
	for _, subdir := range []string{appDir, filepath.Join(dir, "templates")} {
		if err := os.MkdirAll(subdir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	app, err := os.ReadFile(filepath.Join(source, "applications", "sample", "cv.yml"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(appDir, "cv.yml"), string(app))
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runSample(dir string, flags ...string) error {
	root := &cobra.Command{Use: "adparo", SilenceErrors: true, SilenceUsage: true}
	root.PersistentFlags().String("root", dir, "")
	root.AddCommand(NewCommand())
	root.SetArgs(append([]string{"generate", "cv", "sample"}, flags...))
	return root.Execute()
}
