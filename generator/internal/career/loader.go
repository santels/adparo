package career

import (
	"adparo/internal/utils"
	"path/filepath"
)

const RootPath = "../"

func LoadData() (Data, error) {
	var d Data

	files := []struct {
		path string
		dest any
	}{
		{"data/profile.yml", &d.Profile},
		{"data/skills.yml", &d.Skills},
		{"data/experience.yml", &d.Experience},
		{"data/responsibilities.yml", &d.Responsibilities},
		{"data/projects.yml", &d.Projects},
		{"data/achievements.yml", &d.Achievements},
		{"data/education.yml", &d.Education},
		{"data/certifications.yml", &d.Certifications},
	}

	for _, file := range files {
		fullPath := filepath.Join(RootPath, file.path)
		if err := utils.LoadYAML(fullPath, file.dest); err != nil {
			return Data{}, err
		}
	}

	return d, nil
}
