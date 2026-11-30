package cv

import (
	"fmt"
	"strings"
	"text/template"
)

const filePath = "internal/cv/render.tmpl"

func RenderMarkdown(view View) (string, error) {
	tmpl, err := template.New(filePath).ParseFiles(filePath)
	if err != nil {
		return "", fmt.Errorf("parse Markdown template: %w", err)
	}

	var output strings.Builder

	if err := tmpl.ExecuteTemplate(&output, "render.tmpl", view); err != nil {
		return "", fmt.Errorf("render Markdown: %w", err)
	}

	return output.String(), nil
}
