package cv

import (
	"adparo/internal/career"
	"adparo/internal/utils"
	"fmt"
	"path/filepath"
)

func LoadApplication(path string) (ApplicationFile, error) {
	var app ApplicationFile

	fullPath := filepath.Join(career.RootPath, path)
	if err := utils.LoadYAML(fullPath, &app); err != nil {
		return ApplicationFile{}, fmt.Errorf("load application: %w", err)
	}

	return app, nil
}

func LoadTemplate(path string) (TemplateFile, error) {
	var tmpl TemplateFile

	fullPath := filepath.Join(career.RootPath, path)
	if err := utils.LoadYAML(fullPath, &tmpl); err != nil {
		return TemplateFile{}, fmt.Errorf("load template: %w", err)
	}

	return tmpl, nil
}
