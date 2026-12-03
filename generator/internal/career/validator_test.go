package career

import (
	"strings"
	"testing"
)

func TestSampleDataValidates(t *testing.T) {
	d, err := LoadData("../../..")
	if err != nil {
		t.Fatalf("LoadData: %v", err)
	}

	if errs := Validate(d); len(errs) > 0 {
		t.Fatalf("sample data has validation errors:\n%s", strings.Join(errs, "\n"))
	}
}

func TestLoadDataMissingFile(t *testing.T) {
	_, err := LoadData(t.TempDir())
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "profile.yml") {
		t.Fatalf("error should name the missing file: %v", err)
	}
}

func TestValidateValidData(t *testing.T) {
	if errs := Validate(testData()); len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestValidateSkillCategory(t *testing.T) {
	for _, tt := range []struct {
		category string
		valid    bool
	}{
		{"backend", true},
		{"cloud-data", true},
		{"cloud_data", true},
		{"ai-ml-2", true},
		{"Cloud", false},
		{"cloud data", false},
		{"cloud_data-2", false},
		{"-cloud", false},
		{"cloud-", false},
		{"cloud--data", false},
	} {
		t.Run(tt.category, func(t *testing.T) {
			d := testData()
			d.Skills.Skills[0].Category = tt.category
			errs := Validate(d)
			if got := strings.Contains(strings.Join(errs, "\n"), "category must be kebab-case or snake_case"); got == tt.valid {
				t.Fatalf("category %q: errors = %v", tt.category, errs)
			}
		})
	}
}

func TestValidateRequiredFields(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Data)
		want   string
	}{
		{
			name:   "profile name",
			mutate: func(d *Data) { d.Profile.Profile.Name = "" },
			want:   "profile.name is required",
		},
		{
			name:   "skill category",
			mutate: func(d *Data) { d.Skills.Skills[0].Category = "" },
			want:   "skill SKILL-001: name and category are required",
		},
		{
			name:   "position title",
			mutate: func(d *Data) { d.Experience.Employers[0].Positions[0].Title = "" },
			want:   "position JOB-001: title and start are required",
		},
		{
			name:   "achievement short statement",
			mutate: func(d *Data) { d.Achievements.Achievements[0].ShortStatement = "" },
			want:   "achievement ACH-001: title, statement, and short_statement are required",
		},
		{
			name:   "certification issuer",
			mutate: func(d *Data) { d.Certifications.Certifications[0].Issuer = "" },
			want:   "certification CERT-001: name and issuer are required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := testData()
			tt.mutate(&d)
			assertError(t, Validate(d), tt.want)
		})
	}
}

func TestValidateDuplicates(t *testing.T) {
	d := testData()
	d.Skills.Skills = append(d.Skills.Skills, Skill{ID: "SKILL-001", Name: "Duplicate", Category: "frontend"})

	assertError(t, Validate(d), "duplicate skill ID: SKILL-001")
}

func TestValidateUnknownReference(t *testing.T) {
	d := testData()
	d.Experience.Employers[0].Positions[0].ProjectIDs = []string{"PROJ-404"}

	assertError(t, Validate(d), "position JOB-001: unknown project PROJ-404")
}

func TestValidateSingleParent(t *testing.T) {
	d := testData()
	d.Experience.Employers[0].Positions = append(d.Experience.Employers[0].Positions, Position{
		ID:                "JOB-002",
		Title:             "Second",
		Start:             "2020-01",
		ResponsibilityIDs: []string{"RESP-001"},
	})

	assertError(t, Validate(d), "responsibility RESP-001: referenced by more than one position")
}

func TestValidateOrphanedRecord(t *testing.T) {
	d := testData()
	d.Experience.Employers[0].Positions[0].ResponsibilityIDs = []string{"RESP-002"}

	assertError(t, Validate(d), "responsibility RESP-001: not referenced by any position")
}

func TestValidateAchievementSkillSubset(t *testing.T) {
	d := testData()
	d.Projects.Projects[0].TechnologyIDs = []string{"SKILL-001"}
	d.Achievements.Achievements[0].SkillIDs = []string{"SKILL-002"}

	assertError(t, Validate(d), "achievement ACH-001: skill SKILL-002 is not in project PROJ-001 technology_ids")
}

func TestValidateDates(t *testing.T) {
	t.Run("format", func(t *testing.T) {
		d := testData()
		d.Experience.Employers[0].Positions[0].Start = "July 2024"

		assertError(t, Validate(d), "position JOB-001: start must use YYYY-MM")
	})

	t.Run("end before start", func(t *testing.T) {
		d := testData()
		end := "2023-01"
		d.Experience.Employers[0].Positions[0].End = &end

		assertError(t, Validate(d), "position JOB-001: end is before start")
	})

	t.Run("project end without start", func(t *testing.T) {
		d := testData()
		end := "2023-01"
		d.Projects.Projects[0].Dates.End = &end

		assertError(t, Validate(d), "project PROJ-001: end date requires a start date")
	})
}

func TestValidateCurrentPosition(t *testing.T) {
	t.Run("more than one", func(t *testing.T) {
		d := testData()
		d.Experience.Employers[0].Positions = append(d.Experience.Employers[0].Positions, Position{
			ID: "JOB-002", Title: "Second", Start: "2020-01",
		})

		assertError(t, Validate(d), "position JOB-002: more than one current position")
	})

	t.Run("not most recent", func(t *testing.T) {
		d := testData()
		end := "2025-06"
		d.Experience.Employers[0].Positions = append(d.Experience.Employers[0].Positions, Position{
			ID: "JOB-002", Title: "Second", Start: "2025-01", End: &end,
		})

		assertError(t, Validate(d), "position JOB-001: current position is not the most recent")
	})
}

func assertError(t *testing.T, errs []string, want string) {
	t.Helper()
	for _, err := range errs {
		if strings.Contains(err, want) {
			return
		}
	}
	t.Fatalf("missing error %q in:\n%s", want, strings.Join(errs, "\n"))
}
