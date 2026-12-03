package cv

import (
	"adparo/internal/utils"
	"errors"
	"fmt"
	"io/fs"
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

func CreateApplication(root, name string) (string, error) {
	if !validConfigName(name) {
		return "", fmt.Errorf("invalid application name %q: use a single directory name", name)
	}
	applications, err := openConfigDir(root, "applications")
	if err != nil {
		return "", err
	}
	defer func() { _ = applications.Close() }()

	if err := applications.Mkdir(name, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", fmt.Errorf("create application %s: %w", name, err)
	}
	dir, err := openDir(applications, name)
	if err != nil {
		return "", fmt.Errorf("open application %s: %w", name, err)
	}
	defer func() { _ = dir.Close() }()

	const starter = "# yaml-language-server: $schema=../../schemas/application.schema.json\nlayout: default\n"
	err = utils.CreateFile(dir, "cv.yml", []byte(starter))
	if errors.Is(err, fs.ErrExist) {
		return "", fmt.Errorf("application %q already exists", name)
	}
	if err != nil {
		return "", err
	}
	return filepath.Join(dir.Name(), "cv.yml"), nil
}

func OpenApplication(root, name string) (*os.Root, error) {
	if !validConfigName(name) {
		return nil, fmt.Errorf("invalid application name %q: use a directory name from applications/", name)
	}
	applications, err := openConfigDir(root, "applications")
	if err != nil {
		return nil, err
	}
	defer func() { _ = applications.Close() }()

	dir, err := openDir(applications, name)
	if err != nil {
		return nil, fmt.Errorf("open application %s: %w", name, err)
	}
	return dir, nil
}

func LoadApplication(dir *os.Root) (ApplicationFile, error) {
	var app ApplicationFile

	if err := utils.LoadYAMLWith(dir.Open, "cv.yml", &app); err != nil {
		return ApplicationFile{}, fmt.Errorf("load application %s: %w", dir.Name(), err)
	}

	return app, nil
}

func LoadLayout(root, name string) (LayoutFile, error) {
	if !validConfigName(name) {
		return LayoutFile{}, fmt.Errorf("invalid layout name %q: use a name from layouts/", name)
	}
	dir, err := openConfigDir(root, "layouts")
	if err != nil {
		return LayoutFile{}, err
	}
	defer func() { _ = dir.Close() }()

	return loadLayout(dir, name)
}

func loadLayout(dir *os.Root, name string) (LayoutFile, error) {
	var layout LayoutFile
	if err := utils.LoadYAMLWith(dir.Open, name+".yml", &layout); err != nil {
		return LayoutFile{}, fmt.Errorf("load layout %s: %w", name, err)
	}

	return layout, nil
}

func LoadApplications(root string) ([]ApplicationSource, error) {
	dir, err := openConfigDir(root, "applications")
	if err != nil {
		return nil, err
	}
	defer func() { _ = dir.Close() }()

	entries, err := fs.ReadDir(dir.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("read applications: %w", err)
	}

	var sources []ApplicationSource
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !validConfigName(name) {
			return nil, fmt.Errorf("invalid application directory name %q", name)
		}
		appDir, err := openDir(dir, name)
		if err != nil {
			return nil, err
		}
		app, err := LoadApplication(appDir)
		_ = appDir.Close()
		if err != nil {
			return nil, err
		}
		sources = append(sources, ApplicationSource{Name: name, File: app})
	}

	return sources, nil
}

func LoadLayouts(root string) ([]LayoutSource, error) {
	dir, err := openConfigDir(root, "layouts")
	if err != nil {
		return nil, err
	}
	defer func() { _ = dir.Close() }()

	entries, err := fs.ReadDir(dir.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("read layouts: %w", err)
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yml") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".yml")
		if !validConfigName(name) {
			return nil, fmt.Errorf("invalid layout filename %q", entry.Name())
		}
		names = append(names, name)
	}
	sort.Strings(names)

	sources := make([]LayoutSource, 0, len(names))
	for _, name := range names {
		layout, err := loadLayout(dir, name)
		if err != nil {
			return nil, err
		}
		sources = append(sources, LayoutSource{Name: name, File: layout})
	}

	return sources, nil
}

func validConfigName(name string) bool {
	return filepath.IsLocal(name) && name != "." && !strings.ContainsAny(name, `/\`)
}

func openConfigDir(root, name string) (*os.Root, error) {
	project, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("open project: %w", err)
	}
	defer func() { _ = project.Close() }()
	return openDir(project, name)
}

func openDir(root *os.Root, name string) (*os.Root, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", filepath.Join(root.Name(), name))
	}
	return root.OpenRoot(name)
}
