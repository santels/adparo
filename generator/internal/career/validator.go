package career

import (
	"fmt"
	"regexp"
	"strings"
)

var skillCategoryPattern = regexp.MustCompile(`^([a-z0-9]+(-[a-z0-9]+)*|[a-z0-9]+(_[a-z0-9]+)*)$`)

func Validate(d Data) []string {
	var errs []string

	profile := d.Profile.Profile
	if strings.TrimSpace(profile.Name) == "" {
		errs = append(errs, "profile.name is required")
	}
	if strings.TrimSpace(profile.Headline) == "" {
		errs = append(errs, "profile.headline is required")
	}
	if strings.TrimSpace(profile.Summaries["balanced"]) == "" {
		errs = append(errs, "profile.summaries.balanced is required")
	}

	idx := NewIndex(d)

	skillIDs := map[string]bool{}
	projectIDs := map[string]bool{}
	achievementIDs := map[string]bool{}
	responsibilityIDs := map[string]bool{}
	certificationIDs := map[string]bool{}
	educationIDs := map[string]bool{}
	positionIDs := map[string]bool{}
	employerIDs := map[string]bool{}

	for _, s := range d.Skills.Skills {
		checkUniqueID(skillIDs, "skill", s.ID, &errs)
		if strings.TrimSpace(s.Name) == "" || strings.TrimSpace(s.Category) == "" {
			errs = append(errs, "skill "+s.ID+": name and category are required")
		}
		if strings.TrimSpace(s.Category) != "" && !skillCategoryPattern.MatchString(s.Category) {
			errs = append(errs, "skill "+s.ID+": category must be kebab-case or snake_case")
		}
	}

	for _, p := range d.Projects.Projects {
		checkUniqueID(projectIDs, "project", p.ID, &errs)
		if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Description) == "" {
			errs = append(errs, "project "+p.ID+": name and description are required")
		}
	}

	for _, a := range d.Achievements.Achievements {
		checkUniqueID(achievementIDs, "achievement", a.ID, &errs)
		if strings.TrimSpace(a.Title) == "" ||
			strings.TrimSpace(a.Statement) == "" ||
			strings.TrimSpace(a.ShortStatement) == "" {
			errs = append(errs, "achievement "+a.ID+": title, statement, and short_statement are required")
		}
	}

	for _, r := range d.Responsibilities.Responsibilities {
		checkUniqueID(responsibilityIDs, "responsibility", r.ID, &errs)
		if strings.TrimSpace(r.Statement) == "" {
			errs = append(errs, "responsibility "+r.ID+": statement is required")
		}
	}

	for _, c := range d.Certifications.Certifications {
		checkUniqueID(certificationIDs, "certification", c.ID, &errs)
		if strings.TrimSpace(c.Name) == "" || strings.TrimSpace(c.Issuer) == "" {
			errs = append(errs, "certification "+c.ID+": name and issuer are required")
		}
	}

	for _, e := range d.Education.Education {
		checkUniqueID(educationIDs, "education", e.ID, &errs)
		if strings.TrimSpace(e.Institution) == "" || strings.TrimSpace(e.Degree) == "" {
			errs = append(errs, "education "+e.ID+": institution and degree are required")
		}
	}

	responsibilityParents := map[string]int{}
	projectParents := map[string]int{}
	achievementParents := map[string]int{}
	achievementProject := map[string]string{}
	var currentPositions []currentPosition

	for _, e := range d.Experience.Employers {
		checkUniqueID(employerIDs, "employer", e.ID, &errs)
		if strings.TrimSpace(e.Name) == "" {
			errs = append(errs, "employer "+e.ID+": name is required")
		}

		for _, p := range e.Positions {
			checkUniqueID(positionIDs, "position", p.ID, &errs)
			if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Start) == "" {
				errs = append(errs, "position "+p.ID+": title and start are required")
			}
			checkDateRange("position", p.ID, p.Start, p.End, true, &errs)
			if p.End == nil {
				currentPositions = append(currentPositions, currentPosition{id: p.ID, start: p.Start})
			}

			for _, id := range p.ResponsibilityIDs {
				if !responsibilityIDs[id] {
					errs = append(errs, "position "+p.ID+": unknown responsibility "+id)
					continue
				}
				responsibilityParents[id]++
			}
			for _, id := range p.ProjectIDs {
				if !projectIDs[id] {
					errs = append(errs, "position "+p.ID+": unknown project "+id)
					continue
				}
				projectParents[id]++
			}
		}
	}

	for _, p := range d.Projects.Projects {
		start := ""
		if p.Dates.Start != nil {
			start = *p.Dates.Start
		}
		checkDateRange("project", p.ID, start, p.Dates.End, false, &errs)

		for _, id := range p.TechnologyIDs {
			if !skillIDs[id] {
				errs = append(errs, "project "+p.ID+": unknown skill "+id)
			}
		}
		for _, id := range p.AchievementIDs {
			if !achievementIDs[id] {
				errs = append(errs, "project "+p.ID+": unknown achievement "+id)
				continue
			}
			achievementParents[id]++
			achievementProject[id] = p.ID
		}
	}

	for _, a := range d.Achievements.Achievements {
		for _, id := range a.SkillIDs {
			if !skillIDs[id] {
				errs = append(errs, "achievement "+a.ID+": unknown skill "+id)
			}
		}

		projectID, ok := achievementProject[a.ID]
		if !ok {
			continue
		}
		project, ok := idx.Project(projectID)
		if !ok {
			continue
		}
		technologies := map[string]bool{}
		for _, id := range project.TechnologyIDs {
			technologies[id] = true
		}
		for _, id := range a.SkillIDs {
			if skillIDs[id] && !technologies[id] {
				errs = append(errs, fmt.Sprintf(
					"achievement %s: skill %s is not in project %s technology_ids",
					a.ID, id, projectID,
				))
			}
		}
	}

	for _, r := range d.Responsibilities.Responsibilities {
		checkParentCount("responsibility", r.ID, responsibilityParents[r.ID], "position", &errs)
	}
	for _, p := range d.Projects.Projects {
		checkParentCount("project", p.ID, projectParents[p.ID], "position", &errs)
	}
	for _, a := range d.Achievements.Achievements {
		checkParentCount("achievement", a.ID, achievementParents[a.ID], "project", &errs)
	}

	validateCurrentPosition(currentPositions, d, &errs)

	return errs
}

type currentPosition struct {
	id    string
	start string
}

func validateCurrentPosition(current []currentPosition, d Data, errs *[]string) {
	if len(current) > 1 {
		for _, position := range current[1:] {
			*errs = append(*errs, "position "+position.id+": more than one current position")
		}
	}
	if len(current) == 0 {
		return
	}

	latest := current[0]
	for _, employer := range d.Experience.Employers {
		for _, position := range employer.Positions {
			if position.ID == latest.id {
				continue
			}
			if startAfter(position.Start, latest.start) {
				*errs = append(*errs, "position "+latest.id+": current position is not the most recent")
				return
			}
		}
	}
}

func startAfter(a, b string) bool {
	at, errA := ParseMonth(a)
	bt, errB := ParseMonth(b)
	if errA != nil || errB != nil {
		return false
	}
	return at.After(bt)
}

func checkUniqueID(index map[string]bool, kind, id string, errs *[]string) {
	if strings.TrimSpace(id) == "" {
		*errs = append(*errs, kind+" ID is required")
		return
	}
	if index[id] {
		*errs = append(*errs, "duplicate "+kind+" ID: "+id)
	}
	index[id] = true
}

func checkParentCount(kind, id string, count int, parentKind string, errs *[]string) {
	switch {
	case count == 0:
		*errs = append(*errs, kind+" "+id+": not referenced by any "+parentKind)
	case count > 1:
		*errs = append(*errs, kind+" "+id+": referenced by more than one "+parentKind)
	}
}

func checkDateRange(kind, id, start string, end *string, startRequired bool, errs *[]string) {
	if strings.TrimSpace(start) == "" {
		if startRequired {
			return
		}
		if end != nil && strings.TrimSpace(*end) != "" {
			*errs = append(*errs, kind+" "+id+": end date requires a start date")
		}
		return
	}

	startTime, err := ParseMonth(start)
	if err != nil {
		*errs = append(*errs, kind+" "+id+": start must use YYYY-MM")
		return
	}

	if end == nil || strings.TrimSpace(*end) == "" {
		return
	}

	endTime, err := ParseMonth(*end)
	if err != nil {
		*errs = append(*errs, kind+" "+id+": end must use YYYY-MM")
		return
	}

	if endTime.Before(startTime) {
		*errs = append(*errs, kind+" "+id+": end is before start")
	}
}
