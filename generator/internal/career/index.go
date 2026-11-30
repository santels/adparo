package career

// Index provides ID lookups and parent-to-child navigation over career data.
// It is built once and treated as read-only.
type Index struct {
	skills           map[string]Skill
	responsibilities map[string]Responsibility
	projects         map[string]Project
	achievements     map[string]Achievement
	certifications   map[string]Certification
	positions        map[string]Position
	employers        map[string]Employer

	employerByPosition       map[string]string
	positionByResponsibility map[string]string
	positionByProject        map[string]string
	projectByAchievement     map[string]string
}

func NewIndex(d Data) *Index {
	idx := &Index{
		skills:                   make(map[string]Skill),
		responsibilities:         make(map[string]Responsibility),
		projects:                 make(map[string]Project),
		achievements:             make(map[string]Achievement),
		certifications:           make(map[string]Certification),
		positions:                make(map[string]Position),
		employers:                make(map[string]Employer),
		employerByPosition:       make(map[string]string),
		positionByResponsibility: make(map[string]string),
		positionByProject:        make(map[string]string),
		projectByAchievement:     make(map[string]string),
	}

	for _, s := range d.Skills.Skills {
		idx.skills[s.ID] = s
	}
	for _, r := range d.Responsibilities.Responsibilities {
		idx.responsibilities[r.ID] = r
	}
	for _, p := range d.Projects.Projects {
		idx.projects[p.ID] = p
		for _, id := range p.AchievementIDs {
			idx.projectByAchievement[id] = p.ID
		}
	}
	for _, a := range d.Achievements.Achievements {
		idx.achievements[a.ID] = a
	}
	for _, c := range d.Certifications.Certifications {
		idx.certifications[c.ID] = c
	}
	for _, e := range d.Experience.Employers {
		idx.employers[e.ID] = e
		for _, p := range e.Positions {
			idx.positions[p.ID] = p
			idx.employerByPosition[p.ID] = e.ID
			for _, id := range p.ResponsibilityIDs {
				idx.positionByResponsibility[id] = p.ID
			}
			for _, id := range p.ProjectIDs {
				idx.positionByProject[id] = p.ID
			}
		}
	}

	return idx
}

func (i *Index) Skill(id string) (Skill, bool) {
	v, ok := i.skills[id]
	return v, ok
}

func (i *Index) Responsibility(id string) (Responsibility, bool) {
	v, ok := i.responsibilities[id]
	return v, ok
}

func (i *Index) Project(id string) (Project, bool) {
	v, ok := i.projects[id]
	return v, ok
}

func (i *Index) Achievement(id string) (Achievement, bool) {
	v, ok := i.achievements[id]
	return v, ok
}

func (i *Index) Certification(id string) (Certification, bool) {
	v, ok := i.certifications[id]
	return v, ok
}

func (i *Index) Position(id string) (Position, bool) {
	v, ok := i.positions[id]
	return v, ok
}

func (i *Index) Employer(id string) (Employer, bool) {
	v, ok := i.employers[id]
	return v, ok
}

func (i *Index) EmployerForPosition(positionID string) (Employer, bool) {
	employerID, ok := i.employerByPosition[positionID]
	if !ok {
		return Employer{}, false
	}
	return i.Employer(employerID)
}

func (i *Index) PositionForResponsibility(responsibilityID string) (string, bool) {
	v, ok := i.positionByResponsibility[responsibilityID]
	return v, ok
}

func (i *Index) PositionForProject(projectID string) (string, bool) {
	v, ok := i.positionByProject[projectID]
	return v, ok
}

func (i *Index) ProjectForAchievement(achievementID string) (string, bool) {
	v, ok := i.projectByAchievement[achievementID]
	return v, ok
}
