package cv

import (
	"adparo/internal/utils"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	SectionHeader         = "header"
	SectionSummary        = "summary"
	SectionSkills         = "skills"
	SectionExperience     = "experience"
	SectionProjects       = "projects"
	SectionEducation      = "education"
	SectionCertifications = "certifications"
)

var DefaultSections = []string{
	SectionHeader,
	SectionSummary,
	SectionSkills,
	SectionExperience,
	SectionProjects,
	SectionEducation,
	SectionCertifications,
}

var sectionNames = func() map[string]bool {
	names := make(map[string]bool, len(DefaultSections))
	for _, section := range DefaultSections {
		names[section] = true
	}
	return names
}()

type ApplicationSource struct {
	Name string
	File ApplicationFile
}

type LayoutSource struct {
	Name string
	File LayoutFile
}

func LoadApplication(root, name string) (ApplicationFile, error) {
	var app ApplicationFile

	fullPath := filepath.Join(root, "applications", name, "cv.yml")
	if err := utils.LoadYAML(fullPath, &app); err != nil {
		return ApplicationFile{}, fmt.Errorf("load application %s: %w", name, err)
	}

	return app, nil
}

func LoadLayout(root, name string) (LayoutFile, error) {
	var layout LayoutFile

	fullPath := filepath.Join(root, "layouts", name+".yml")
	if err := utils.LoadYAML(fullPath, &layout); err != nil {
		return LayoutFile{}, fmt.Errorf("load layout %s: %w", name, err)
	}

	return layout, nil
}

func LoadApplications(root string) ([]ApplicationSource, error) {
	dir := filepath.Join(root, "applications")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read applications: %w", err)
	}

	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, entry.Name(), "cv.yml")); err != nil {
			return nil, fmt.Errorf("application %s: missing cv.yml", entry.Name())
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	sources := make([]ApplicationSource, 0, len(names))
	for _, name := range names {
		app, err := LoadApplication(root, name)
		if err != nil {
			return nil, err
		}
		sources = append(sources, ApplicationSource{Name: name, File: app})
	}

	return sources, nil
}

func LoadLayouts(root string) ([]LayoutSource, error) {
	dir := filepath.Join(root, "layouts")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read layouts: %w", err)
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yml") {
			continue
		}
		names = append(names, strings.TrimSuffix(entry.Name(), ".yml"))
	}
	sort.Strings(names)

	sources := make([]LayoutSource, 0, len(names))
	for _, name := range names {
		layout, err := LoadLayout(root, name)
		if err != nil {
			return nil, err
		}
		sources = append(sources, LayoutSource{Name: name, File: layout})
	}

	return sources, nil
}
