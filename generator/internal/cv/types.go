package cv

import "adparo/internal/career"

type LayoutFile struct {
	Name           string       `yaml:"name"`
	SummaryVariant string       `yaml:"summary_variant"`
	Sections       []string     `yaml:"sections"`
	SkillGroups    []SkillGroup `yaml:"skill_groups"`
}

type SkillGroup struct {
	Label      string   `yaml:"label"`
	Categories []string `yaml:"categories"`
}

type ApplicationFile struct {
	Layout         string    `yaml:"layout"`
	SummaryVariant string    `yaml:"summary_variant"`
	Include        Include   `yaml:"include"`
	Overrides      Overrides `yaml:"overrides"`
}

type Overrides struct {
	Summary          *string           `yaml:"summary"`
	Responsibilities map[string]string `yaml:"responsibilities"`
	Achievements     map[string]string `yaml:"achievements"`
}

type Include struct {
	Positions      []string `yaml:"positions"`
	Projects       []string `yaml:"projects"`
	Achievements   []string `yaml:"achievements"`
	Skills         []string `yaml:"skills"`
	Certifications []string `yaml:"certifications"`
}

type SkillGroupView struct {
	Label  string
	Skills []career.Skill
}

type PositionView struct {
	ID               string
	Title            string
	Start            string
	End              *string
	Responsibilities []career.Responsibility
}

type EmployerView struct {
	ID        string
	Name      string
	Location  string
	Positions []PositionView
}

type ProjectView struct {
	ID           string
	Name         string
	Role         string
	Description  string
	Skills       []career.Skill
	Achievements []career.Achievement
}

type View struct {
	Name           string
	Headline       string
	Location       string
	Summary        string
	Contact        career.Contact
	Sections       []string
	SkillGroups    []SkillGroupView
	Employers      []EmployerView
	Projects       []ProjectView
	Education      []career.Education
	Certifications []career.Certification
}
