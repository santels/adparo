package career

import (
	"strings"
)

func Validate(d Data) []string {
	var errs []string

	profile := d.Profile.Profile
	if strings.TrimSpace(profile.Name) == "" {
		errs = append(errs, "profile.name is required")
	}
	if strings.TrimSpace(profile.Headline) == "" {
		errs = append(errs, "profile.headline is required")
	}
	if profile.Summaries["balanced"] == "" {
		errs = append(errs, "profile.summaries.balanced is required")
	}

	skills := map[string]bool{}
	projects := map[string]bool{}
	achievements := map[string]bool{}
	responsibilities := map[string]bool{}
	certifications := map[string]bool{}
	positions := map[string]bool{}
	employers := map[string]bool{}

	for _, s := range d.Skills.Skills {
		checkUniqueID(skills, "skill", s.ID, &errs)
		if s.Name == "" || s.Category == "" {
			errs = append(errs, "skill "+s.ID+": name and category are required")
		}
	}

	for _, p := range d.Projects.Projects {
		checkUniqueID(projects, "project", p.ID, &errs)
		if p.Name == "" || p.Description == "" {
			errs = append(errs, "project "+p.ID+": name and description are required")
		}
	}

	for _, a := range d.Achievements.Achievements {
		checkUniqueID(achievements, "achievement", a.ID, &errs)
		if a.Title == "" || a.Statement == "" {
			errs = append(errs, "achievement "+a.ID+": title and statement are required")
		}
	}

	for _, r := range d.Responsibilities.Responsibilities {
		checkUniqueID(responsibilities, "responsibility", r.ID, &errs)
		if r.Statement == "" {
			errs = append(errs, "responsibility "+r.ID+": statement is required")
		}
	}

	for _, c := range d.Certifications.Certifications {
		checkUniqueID(certifications, "certification", c.ID, &errs)
		if c.Name == "" || c.Issuer == "" {
			errs = append(errs, "certification "+c.ID+": name and issuer are required")
		}
	}

	for _, e := range d.Experience.Employers {
		checkUniqueID(employers, "employer", e.ID, &errs)
		if e.Name == "" {
			errs = append(errs, "employer "+e.ID+": name is required")
		}

		for _, p := range e.Positions {
			checkUniqueID(positions, "position", p.ID, &errs)
			if p.Title == "" || p.Start == "" {
				errs = append(errs, "position "+p.ID+": title and start are required")
			}
		}
	}

	for _, p := range d.Projects.Projects {
		if !employers[p.EmployerID] {
			errs = append(errs, "project "+p.ID+": unknown employer "+p.EmployerID)
		}
		if !positions[p.PositionID] {
			errs = append(errs, "project "+p.ID+": unknown position "+p.PositionID)
		}
		for _, id := range p.TechnologyIDs {
			if !skills[id] {
				errs = append(errs, "project "+p.ID+": unknown skill "+id)
			}
		}
		for _, id := range p.AchievementIDs {
			if !achievements[id] {
				errs = append(errs, "project "+p.ID+": unknown achievement "+id)
			}
		}
	}

	for _, a := range d.Achievements.Achievements {
		if !projects[a.ProjectID] {
			errs = append(errs, "achievement "+a.ID+": unknown project "+a.ProjectID)
		}
		if !positions[a.PositionID] {
			errs = append(errs, "achievement "+a.ID+": unknown position "+a.PositionID)
		}
		for _, id := range a.SkillIDs {
			if !skills[id] {
				errs = append(errs, "achievement "+a.ID+": unknown skill "+id)
			}
		}
	}

	for _, e := range d.Experience.Employers {
		for _, p := range e.Positions {
			for _, id := range p.ProjectIDs {
				if !projects[id] {
					errs = append(errs, "position "+p.ID+": unknown project "+id)
				}
			}
			for _, id := range p.ResponsibilityIDs {
				if !responsibilities[id] {
					errs = append(errs, "position "+p.ID+": unknown responsibility "+id)
				}
			}
		}
	}

	for _, s := range d.Skills.Skills {
		for _, id := range s.ProjectIDs {
			if !projects[id] {
				errs = append(errs, "skill "+s.ID+": unknown project "+id)
			}
		}
		for _, id := range s.AchievementIDs {
			if !achievements[id] {
				errs = append(errs, "skill "+s.ID+": unknown achievement "+id)
			}
		}
	}

	for _, r := range d.Responsibilities.Responsibilities {
		if !positions[r.PositionID] {
			errs = append(errs, "responsibility "+r.ID+": unknown position "+r.PositionID)
		}
	}

	return errs
}

func checkUniqueID(index map[string]bool, kind, id string, errs *[]string) {
	if index[id] {
		*errs = append(*errs, "duplicate "+kind+" ID: "+id)
	}
	index[id] = true
}
