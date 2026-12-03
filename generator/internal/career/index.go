package career

type Index struct {
	skills               map[string]Skill
	responsibilities     map[string]Responsibility
	projects             map[string]Project
	achievements         map[string]Achievement
	certifications       map[string]Certification
	positions            map[string]Position
	projectByAchievement map[string]string
}

func NewIndex(d Data) *Index {
	idx := &Index{
		skills:               make(map[string]Skill),
		responsibilities:     make(map[string]Responsibility),
		projects:             make(map[string]Project),
		achievements:         make(map[string]Achievement),
		certifications:       make(map[string]Certification),
		positions:            make(map[string]Position),
		projectByAchievement: make(map[string]string),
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
		for _, p := range e.Positions {
			idx.positions[p.ID] = p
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

func (i *Index) ProjectForAchievement(achievementID string) (string, bool) {
	v, ok := i.projectByAchievement[achievementID]
	return v, ok
}
