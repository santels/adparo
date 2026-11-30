package career

type Contact struct {
	Phone    string `yaml:"phone"`
	Email    string `yaml:"email"`
	LinkedIn string `yaml:"linkedin"`
	GitHub   string `yaml:"github"`
	Website  string `yaml:"website"`
}

type ProfileFile struct {
	Profile struct {
		Name      string            `yaml:"name"`
		Location  string            `yaml:"location"`
		Headline  string            `yaml:"headline"`
		Contact   Contact           `yaml:"contact"`
		Summaries map[string]string `yaml:"summaries"`
	} `yaml:"profile"`
}

type Skill struct {
	ID             string   `yaml:"id"`
	Name           string   `yaml:"name"`
	Category       string   `yaml:"category"`
	ProjectIDs     []string `yaml:"project_ids"`
	AchievementIDs []string `yaml:"achievement_ids"`
}
type SkillsFile struct {
	Skills []Skill `yaml:"skills"`
}

type Employer struct {
	ID        string     `yaml:"id"`
	Name      string     `yaml:"name"`
	Location  string     `yaml:"location"`
	Positions []Position `yaml:"positions"`
}

type Position struct {
	ID                string   `yaml:"id"`
	Title             string   `yaml:"title"`
	Start             string   `yaml:"start"`
	End               *string  `yaml:"end"`
	ResponsibilityIDs []string `yaml:"responsibility_ids"`
	ProjectIDs        []string `yaml:"project_ids"`
}

type ExperienceFile struct {
	Employers []Employer `yaml:"employers"`
}

type Responsibility struct {
	ID         string `yaml:"id"`
	PositionID string `yaml:"position_id"`
	Title      string `yaml:"title"`
	Statement  string `yaml:"statement"`
}
type ResponsibilitiesFile struct {
	Responsibilities []Responsibility `yaml:"responsibilities"`
}

type Project struct {
	ID             string   `yaml:"id"`
	Name           string   `yaml:"name"`
	EmployerID     string   `yaml:"employer_id"`
	PositionID     string   `yaml:"position_id"`
	Role           string   `yaml:"role"`
	Description    string   `yaml:"description"`
	TechnologyIDs  []string `yaml:"technology_ids"`
	AchievementIDs []string `yaml:"achievement_ids"`
}
type ProjectsFile struct {
	Projects []Project `yaml:"projects"`
}

type Achievement struct {
	ID             string   `yaml:"id"`
	Title          string   `yaml:"title"`
	ProjectID      string   `yaml:"project_id"`
	PositionID     string   `yaml:"position_id"`
	Statement      string   `yaml:"statement"`
	ShortStatement string   `yaml:"short_statement"`
	SkillIDs       []string `yaml:"skill_ids"`
	Visibility     string   `yaml:"visibility"`
}
type AchievementsFile struct {
	Achievements []Achievement `yaml:"achievements"`
}

type Education struct {
	Institution    string `yaml:"institution"`
	Degree         string `yaml:"degree"`
	Field          string `yaml:"field"`
	GraduationYear *int   `yaml:"graduation_year"`
}
type EducationFile struct {
	Education []Education `yaml:"education"`
}

type Certification struct {
	ID     string `yaml:"id"`
	Name   string `yaml:"name"`
	Issuer string `yaml:"issuer"`
	Status string `yaml:"status"`
}
type CertificationsFile struct {
	Certifications []Certification `yaml:"certifications"`
}

type Data struct {
	Profile          ProfileFile
	Skills           SkillsFile
	Experience       ExperienceFile
	Responsibilities ResponsibilitiesFile
	Projects         ProjectsFile
	Achievements     AchievementsFile
	Education        EducationFile
	Certifications   CertificationsFile
}
