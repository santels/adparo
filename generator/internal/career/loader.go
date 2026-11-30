package career

import (
	"adparo/internal/utils"
	"path/filepath"
)

func LoadData(root string) (Data, error) {
	var d Data

	files := []struct {
		path string
		dest any
	}{
		{"profile.yml", &d.Profile},
		{"skills.yml", &d.Skills},
		{"experience.yml", &d.Experience},
		{"responsibilities.yml", &d.Responsibilities},
		{"projects.yml", &d.Projects},
		{"achievements.yml", &d.Achievements},
		{"education.yml", &d.Education},
		{"certifications.yml", &d.Certifications},
	}

	for _, file := range files {
		fullPath := filepath.Join(root, "data", file.path)
		if err := utils.LoadYAML(fullPath, file.dest); err != nil {
			return Data{}, err
		}
	}

	return d, nil
}
