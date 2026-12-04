package cv

import (
	"adparo/internal/career"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func ValidateLayout(d career.Data, layout LayoutFile) (errs, warnings []string) {
	if strings.TrimSpace(layout.Name) == "" {
		errs = append(errs, "name is required")
	}
	if strings.TrimSpace(layout.SummaryVariant) == "" {
		errs = append(errs, "summary_variant is required")
	} else if _, err := lookupSummary(d, layout.SummaryVariant); err != nil {
		errs = append(errs, err.Error())
	}

	seenSections := map[string]bool{}
	for _, section := range layout.Sections {
		if !sectionNames[section] {
			errs = append(errs, "unknown section "+section)
			continue
		}
		if seenSections[section] {
			errs = append(errs, "duplicate section "+section)
		}
		seenSections[section] = true
	}

	categoryGroup := map[string]string{}
	for _, group := range layout.SkillGroups {
		if strings.TrimSpace(group.Label) == "" {
			errs = append(errs, "skill group label is required")
		}
		if len(group.Categories) == 0 {
			errs = append(errs, "skill group "+group.Label+": at least one category is required")
		}
		for _, category := range group.Categories {
			if strings.TrimSpace(category) == "" {
				errs = append(errs, "skill group "+group.Label+": category is required")
				continue
			}
			if previous, ok := categoryGroup[category]; ok {
				errs = append(errs, fmt.Sprintf(
					"category %q is in both %q and %q",
					category, previous, group.Label,
				))
				continue
			}
			categoryGroup[category] = group.Label
		}
	}

	if len(layout.SkillGroups) > 0 {
		reported := map[string]bool{}
		for _, skill := range d.Skills.Skills {
			if _, ok := categoryGroup[skill.Category]; ok || reported[skill.Category] {
				continue
			}
			reported[skill.Category] = true
			warnings = append(warnings, fmt.Sprintf(
				"skill category %q is not in any skill group", skill.Category,
			))
		}
	}

	return errs, warnings
}

func ValidateApplication(d career.Data, app ApplicationFile) (errs, warnings []string) {
	if strings.TrimSpace(app.Layout) == "" {
		errs = append(errs, "layout is required")
	}
	if app.SummaryVariant != "" {
		if _, err := lookupSummary(d, app.SummaryVariant); err != nil {
			errs = append(errs, err.Error())
		}
	}

	idx := career.NewIndex(d)

	checkInclude("position", app.Include.Positions, exists(idx.Position), &errs)
	checkInclude("project", app.Include.Projects, exists(idx.Project), &errs)
	checkInclude("achievement", app.Include.Achievements, exists(idx.Achievement), &errs)
	checkInclude("skill", app.Include.Skills, exists(idx.Skill), &errs)
	checkInclude("certification", app.Include.Certifications, exists(idx.Certification), &errs)

	includedProjects := map[string]bool{}
	for _, project := range selectProjects(d, app.Include.Projects) {
		includedProjects[project.ID] = true
	}

	includedAchievements := map[string]bool{}
	for _, id := range app.Include.Achievements {
		if _, ok := idx.Achievement(id); !ok {
			continue
		}
		projectID, ok := idx.ProjectForAchievement(id)
		if !ok {
			errs = append(errs, "achievement "+id+" is not attached to any project")
			continue
		}
		if !includedProjects[projectID] {
			errs = append(errs, fmt.Sprintf(
				"achievement %s belongs to project %s, which is not included",
				id, projectID,
			))
			continue
		}
		includedAchievements[id] = true
	}

	if app.Overrides.Summary != nil && strings.TrimSpace(*app.Overrides.Summary) == "" {
		errs = append(errs, "overrides.summary must not be blank")
	}
	if len(app.Overrides.Responsibilities) > 0 {
		includedPositions := idSet(app.Include.Positions)
		includedResponsibilities := map[string]bool{}
		for _, employer := range d.Experience.Employers {
			for _, position := range employer.Positions {
				if len(includedPositions) == 0 || includedPositions[position.ID] {
					for _, id := range position.ResponsibilityIDs {
						includedResponsibilities[id] = true
					}
				}
			}
		}
		checkOverrides("responsibilities", app.Overrides.Responsibilities, exists(idx.Responsibility), includedResponsibilities, &errs)
	}
	checkOverrides("achievements", app.Overrides.Achievements, exists(idx.Achievement), includedAchievements, &errs)

	return errs, warnings
}

func checkOverrides(kind string, overrides map[string]string, exists func(string) bool, included map[string]bool, errs *[]string) {
	for _, id := range slices.Sorted(maps.Keys(overrides)) {
		field := fmt.Sprintf("overrides.%s[%q]", kind, id)
		switch {
		case !exists(id):
			*errs = append(*errs, field+": unknown record")
		case !included[id]:
			*errs = append(*errs, field+": record is not included")
		case strings.TrimSpace(overrides[id]) == "":
			*errs = append(*errs, field+": text must not be blank")
		}
	}
}

func lookupSummary(d career.Data, variant string) (string, error) {
	summary, ok := d.Profile.Profile.Summaries[variant]
	if !ok {
		return "", fmt.Errorf("unknown summary variant %q", variant)
	}
	if strings.TrimSpace(summary) == "" {
		return "", fmt.Errorf("empty summary variant %q", variant)
	}
	return summary, nil
}

func checkInclude(kind string, ids []string, exists func(string) bool, errs *[]string) {
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			*errs = append(*errs, "duplicate "+kind+" "+id)
		}
		seen[id] = true
		if !exists(id) {
			*errs = append(*errs, "unknown "+kind+" "+id)
		}
	}
}

func exists[T any](get func(string) (T, bool)) func(string) bool {
	return func(id string) bool {
		_, ok := get(id)
		return ok
	}
}
