package cv

import "adparo/internal/career"

type TemplateFile struct {
	Name           string   `yaml:"name"`
	SummaryVariant string   `yaml:"summary_variant"`
	Sections       []string `yaml:"sections"`
}

type ApplicationFile struct {
	Template       string `yaml:"template"`
	SummaryVariant string `yaml:"summary_variant"`
	Include        struct {
		Projects       []string `yaml:"projects"`
		Achievements   []string `yaml:"achievements"`
		Skills         []string `yaml:"skills"`
		Certifications []string `yaml:"certifications"`
	} `yaml:"include"`
}

type PositionView struct {
	ID               string
	Title            string
	Start            string
	End              *string
	Responsibilities []career.Responsibility
	Projects         []career.Project
}

type EmployerView struct {
	ID        string
	Name      string
	Location  string
	Positions []PositionView
}

type View struct {
	Name, Headline, Location, Summary string
	Contact                           career.Contact
	Skills                            []career.Skill
	Employers                         []EmployerView
	Projects                          []career.Project
	Achievements                      []career.Achievement
	Education                         []career.Education
	Certifications                    []career.Certification
}
