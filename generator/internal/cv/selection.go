package cv

import (
	"fmt"
	"sort"
	"time"

	"adparo/internal/career"
	"adparo/internal/utils"
)

func BuildView(
	data career.Data,
	app ApplicationFile,
	layout LayoutFile,
) (View, error) {
	idx := career.NewIndex(data)

	var summary string
	if app.Overrides.Summary != nil {
		summary = *app.Overrides.Summary
	} else {
		variant := app.SummaryVariant
		if variant == "" {
			variant = layout.SummaryVariant
		}
		if variant == "" {
			return View{}, fmt.Errorf("no summary variant selected")
		}
		var err error
		summary, err = lookupSummary(data, variant)
		if err != nil {
			return View{}, err
		}
	}

	sections := layout.Sections
	if len(sections) == 0 {
		sections = DefaultSections
	}

	v := View{
		Name:      data.Profile.Profile.Name,
		Headline:  data.Profile.Profile.Headline,
		Location:  data.Profile.Profile.Location,
		Contact:   data.Profile.Profile.Contact,
		Summary:   summary,
		Sections:  append([]string(nil), sections...),
		Education: data.Education.Education,
	}

	includedSkills := selectIncluded(
		data.Skills.Skills,
		app.Include.Skills,
		func(s career.Skill) string { return s.ID },
	)
	v.SkillGroups = groupSkills(includedSkills, layout.SkillGroups)

	employers, err := buildEmployers(data, idx, app.Include.Positions, app.Overrides.Responsibilities)
	if err != nil {
		return View{}, err
	}
	v.Employers = employers

	projects, err := buildProjects(data, idx, app.Include.Projects, app.Include.Achievements, app.Overrides.Achievements)
	if err != nil {
		return View{}, err
	}
	v.Projects = projects

	v.Certifications = selectIncluded(
		data.Certifications.Certifications,
		app.Include.Certifications,
		func(c career.Certification) string { return c.ID },
	)

	return v, nil
}

func buildEmployers(
	data career.Data,
	idx *career.Index,
	wanted []string,
	overrides map[string]string,
) ([]EmployerView, error) {
	include := idSet(wanted)

	var views []EmployerView
	for _, employer := range data.Experience.Employers {
		var positions []PositionView
		for _, position := range employer.Positions {
			if len(include) > 0 && !include[position.ID] {
				continue
			}

			responsibilities, err := resolveAll(
				position.ResponsibilityIDs,
				idx.Responsibility,
				"responsibility",
			)
			if err != nil {
				return nil, fmt.Errorf("position %s: %w", position.ID, err)
			}
			for i, responsibility := range responsibilities {
				if statement, ok := overrides[responsibility.ID]; ok {
					responsibilities[i].Statement = statement
				}
			}

			positions = append(positions, PositionView{
				ID:               position.ID,
				Title:            position.Title,
				Start:            position.Start,
				End:              position.End,
				Responsibilities: responsibilities,
			})
		}

		if len(positions) == 0 {
			continue
		}

		sort.SliceStable(positions, func(i, j int) bool {
			return monthAfter(positions[i].Start, positions[j].Start)
		})

		views = append(views, EmployerView{
			ID:        employer.ID,
			Name:      employer.Name,
			Location:  employer.Location,
			Positions: positions,
		})
	}

	sort.SliceStable(views, func(i, j int) bool {
		a := views[i].Positions[0].Start
		b := views[j].Positions[0].Start
		if a == b {
			return views[i].Name < views[j].Name
		}
		return monthAfter(a, b)
	})

	return views, nil
}

func buildProjects(
	data career.Data,
	idx *career.Index,
	wantedProjects []string,
	wantedAchievements []string,
	overrides map[string]string,
) ([]ProjectView, error) {
	projects := selectProjects(data, wantedProjects)
	achievementFilter := idSet(wantedAchievements)

	var views []ProjectView
	for _, project := range projects {
		skills, err := resolveAll(project.TechnologyIDs, idx.Skill, "skill")
		if err != nil {
			return nil, fmt.Errorf("project %s: %w", project.ID, err)
		}

		var achievements []career.Achievement
		for _, id := range project.AchievementIDs {
			if !achievementFilter[id] {
				continue
			}

			achievement, ok := idx.Achievement(id)
			if !ok {
				return nil, fmt.Errorf("project %s: unknown achievement %s", project.ID, id)
			}
			if statement, ok := overrides[id]; ok {
				achievement.ShortStatement = statement
			}
			achievements = append(achievements, achievement)
		}

		views = append(views, ProjectView{
			ID:           project.ID,
			Name:         project.Name,
			Role:         project.Role,
			Description:  project.Description,
			Skills:       skills,
			Achievements: achievements,
		})
	}

	return views, nil
}

func groupSkills(skills []career.Skill, groups []SkillGroup) []SkillGroupView {
	if len(groups) == 0 {
		if len(skills) == 0 {
			return nil
		}
		return []SkillGroupView{{Skills: skills}}
	}

	assigned := map[string]bool{}
	views := make([]SkillGroupView, 0, len(groups)+1)

	for _, group := range groups {
		categories := idSet(group.Categories)

		var members []career.Skill
		for _, skill := range skills {
			if assigned[skill.ID] || !categories[skill.Category] {
				continue
			}
			members = append(members, skill)
			assigned[skill.ID] = true
		}

		if len(members) > 0 {
			views = append(views, SkillGroupView{Label: group.Label, Skills: members})
		}
	}

	var other []career.Skill
	for _, skill := range skills {
		if !assigned[skill.ID] {
			other = append(other, skill)
		}
	}
	if len(other) > 0 {
		views = append(views, SkillGroupView{Label: "Other", Skills: other})
	}

	return views
}

func selectIncluded[E any](all []E, want []string, get func(E) string) []E {
	if len(want) == 0 {
		return all
	}
	return utils.FilterByIDs(all, want, get)
}

func selectProjects(data career.Data, want []string) []career.Project {
	return selectIncluded(data.Projects.Projects, want, func(project career.Project) string { return project.ID })
}

func resolveAll[T any](
	ids []string,
	get func(string) (T, bool),
	kind string,
) ([]T, error) {
	out := make([]T, 0, len(ids))
	for _, id := range ids {
		item, ok := get(id)
		if !ok {
			return nil, fmt.Errorf("unknown %s %s", kind, id)
		}
		out = append(out, item)
	}
	return out, nil
}

func idSet(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

func monthAfter(a, b string) bool {
	return monthValue(a).After(monthValue(b))
}

func monthValue(value string) time.Time {
	parsed, err := career.ParseMonth(value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}
