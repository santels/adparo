package career

import "testing"

func testData() Data {
	var d Data

	d.Profile.Profile = Profile{
		ID:       "PROFILE-001",
		Name:     "Alex Rivera",
		Headline: "Lead Software Engineer",
		Summaries: map[string]string{
			"balanced": "Lead Software Engineer.",
		},
	}

	d.Skills.Skills = []Skill{
		{ID: "SKILL-001", Name: "Angular", Category: "frontend"},
		{ID: "SKILL-002", Name: ".NET", Category: "backend"},
	}
	d.Responsibilities.Responsibilities = []Responsibility{
		{ID: "RESP-001", Title: "Direction", Statement: "Set direction."},
		{ID: "RESP-002", Title: "Delivery", Statement: "Own delivery."},
	}
	d.Projects.Projects = []Project{
		{ID: "PROJ-001", Name: "Platform", Description: "A platform.", TechnologyIDs: []string{"SKILL-001", "SKILL-002"}, AchievementIDs: []string{"ACH-001"}},
	}
	d.Achievements.Achievements = []Achievement{
		{ID: "ACH-001", Title: "Shipped", Statement: "Shipped it.", ShortStatement: "Shipped.", Visibility: "public_cv"},
	}
	d.Certifications.Certifications = []Certification{
		{ID: "CERT-001", Name: "Azure", Issuer: "Microsoft"},
	}
	d.Experience.Employers = []Employer{
		{
			ID:   "EMP-001",
			Name: "Northwind",
			Positions: []Position{
				{
					ID:                "JOB-001",
					Title:             "Lead",
					Start:             "2024-07",
					ResponsibilityIDs: []string{"RESP-001", "RESP-002"},
					ProjectIDs:        []string{"PROJ-001"},
				},
			},
		},
	}

	return d
}

func TestIndexLookups(t *testing.T) {
	idx := NewIndex(testData())

	if _, ok := idx.Skill("SKILL-001"); !ok {
		t.Fatal("expected skill SKILL-001")
	}
	if _, ok := idx.Responsibility("RESP-001"); !ok {
		t.Fatal("expected responsibility RESP-001")
	}
	if _, ok := idx.Project("PROJ-001"); !ok {
		t.Fatal("expected project PROJ-001")
	}
	if _, ok := idx.Achievement("ACH-001"); !ok {
		t.Fatal("expected achievement ACH-001")
	}
	if _, ok := idx.Certification("CERT-001"); !ok {
		t.Fatal("expected certification CERT-001")
	}
	if _, ok := idx.Position("JOB-001"); !ok {
		t.Fatal("expected position JOB-001")
	}
	if _, ok := idx.Employer("EMP-001"); !ok {
		t.Fatal("expected employer EMP-001")
	}
	if _, ok := idx.Skill("MISSING"); ok {
		t.Fatal("did not expect missing skill")
	}
}

func TestIndexParentLinks(t *testing.T) {
	idx := NewIndex(testData())

	employer, ok := idx.EmployerForPosition("JOB-001")
	if !ok || employer.ID != "EMP-001" {
		t.Fatalf("EmployerForPosition = %v, %v", employer.ID, ok)
	}

	if position, ok := idx.PositionForResponsibility("RESP-002"); !ok || position != "JOB-001" {
		t.Fatalf("PositionForResponsibility = %q, %v", position, ok)
	}

	if position, ok := idx.PositionForProject("PROJ-001"); !ok || position != "JOB-001" {
		t.Fatalf("PositionForProject = %q, %v", position, ok)
	}

	if project, ok := idx.ProjectForAchievement("ACH-001"); !ok || project != "PROJ-001" {
		t.Fatalf("ProjectForAchievement = %q, %v", project, ok)
	}
}
