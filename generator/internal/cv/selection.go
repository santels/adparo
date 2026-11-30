package cv

import (
	"adparo/internal/career"
	"adparo/internal/utils"
	"fmt"
)

func BuildView(
	data career.Data,
	app ApplicationFile,
	tmpl TemplateFile,
) (View, error) {
	v := View{
		Name:     data.Profile.Profile.Name,
		Headline: data.Profile.Profile.Headline,
		Location: data.Profile.Profile.Location,
		Contact:  data.Profile.Profile.Contact,
	}

	variant := app.SummaryVariant
	if variant == "" {
		variant = tmpl.SummaryVariant
	}

	summary := data.Profile.Profile.Summaries[variant]
	if summary == "" {
		return View{}, fmt.Errorf(
			"unknown or empty summary variant: %s",
			variant,
		)
	}
	v.Summary = summary

	v.Skills = utils.Filter(
		data.Skills.Skills,
		app.Include.Skills,
		func(x career.Skill) string { return x.ID },
	)

	v.Projects = utils.Filter(
		data.Projects.Projects,
		app.Include.Projects,
		func(x career.Project) string { return x.ID },
	)

	v.Achievements = utils.Filter(
		data.Achievements.Achievements,
		app.Include.Achievements,
		func(x career.Achievement) string { return x.ID },
	)

	v.Certifications = utils.Filter(
		data.Certifications.Certifications,
		app.Include.Certifications,
		func(x career.Certification) string { return x.ID },
	)

	v.Education = data.Education.Education
	v.Employers = utils.Select(data.Experience.Employers, func(emp career.Employer) EmployerView {
		return EmployerView{
			ID:       emp.ID,
			Name:     emp.Name,
			Location: emp.Location,
			Positions: utils.Select(emp.Positions, func(pos career.Position) PositionView {
				return PositionView{
					ID:    pos.ID,
					Title: pos.Title,
					Start: pos.Start,
					End:   pos.End,
					// TODO: Responsibilities and Projects to be mapped. We've got their IDs and need to get their objects
				}
			}),
		}
	})

	return v, nil
}
