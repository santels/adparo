package cv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"adparo/internal/career"
)

const testRoot = "../../.."

func loadSample(t *testing.T) (career.Data, ApplicationFile, LayoutFile) {
	t.Helper()

	data, err := career.LoadData(testRoot)
	if err != nil {
		t.Fatalf("LoadData: %v", err)
	}

	appDir, err := OpenApplication(testRoot, "sample")
	if err != nil {
		t.Fatalf("OpenApplication: %v", err)
	}
	defer func() {
		if err := appDir.Close(); err != nil {
			t.Fatalf("close application directory: %v", err)
		}
	}()
	app, err := LoadApplication(appDir)
	if err != nil {
		t.Fatalf("LoadApplication: %v", err)
	}

	layout, err := LoadLayout(testRoot, "default")
	if err != nil {
		t.Fatalf("LoadLayout: %v", err)
	}

	return data, app, layout
}

func TestLoadAllSources(t *testing.T) {
	applications, err := LoadApplications(testRoot)
	if err != nil {
		t.Fatalf("LoadApplications: %v", err)
	}
	if len(applications) != 1 || applications[0].Name != "sample" {
		t.Fatalf("applications = %+v", applications)
	}

	layouts, err := LoadLayouts(testRoot)
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	if len(layouts) != 2 {
		t.Fatalf("layouts = %+v", layouts)
	}
}

func TestLoadApplicationsMissingFile(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "applications", "broken"), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := LoadApplications(root)
	if err == nil || !strings.Contains(err.Error(), "broken") {
		t.Fatalf("error = %v", err)
	}
}

func TestLoadConfigRequiresLocalNames(t *testing.T) {
	if _, err := OpenApplication(testRoot, "nested/sample"); err == nil {
		t.Error("opened an application with a multi-component name")
	}
	if _, err := LoadLayout(testRoot, "nested/default"); err == nil {
		t.Error("loaded a layout with a multi-component name")
	}
}

func TestLoadLayoutRejectsSymlinkOutsideLayouts(t *testing.T) {
	root := t.TempDir()
	layouts := filepath.Join(root, "layouts")
	if err := os.Mkdir(layouts, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "example.yml")
	if err := os.WriteFile(path, []byte("name: Example\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, filepath.Join(layouts, "example.yml")); err != nil {
		t.Skipf("could not create symlink: %v", err)
	}
	if _, err := LoadLayout(root, "example"); err == nil {
		t.Fatal("loaded a layout from outside layouts/")
	}
}

func TestSampleLayoutValidates(t *testing.T) {
	data, _, layout := loadSample(t)

	errs, warnings := ValidateLayout(data, layout)
	if len(errs) > 0 {
		t.Fatalf("errors: %v", errs)
	}
	if len(warnings) > 0 {
		t.Fatalf("warnings: %v", warnings)
	}
}

func TestSampleApplicationValidates(t *testing.T) {
	data, app, _ := loadSample(t)

	errs, warnings := ValidateApplication(data, app)
	if len(errs) > 0 {
		t.Fatalf("errors: %v", errs)
	}
	if len(warnings) > 0 {
		t.Fatalf("warnings: %v", warnings)
	}
}

func TestLayoutValidation(t *testing.T) {
	t.Run("unknown section", func(t *testing.T) {
		data, _, layout := loadSample(t)
		layout.Sections = append(layout.Sections, "references")

		errs, _ := ValidateLayout(data, layout)
		assertContains(t, errs, "unknown section references")
	})

	t.Run("duplicate section", func(t *testing.T) {
		data, _, layout := loadSample(t)
		layout.Sections = append(layout.Sections, SectionSkills)

		errs, _ := ValidateLayout(data, layout)
		assertContains(t, errs, "duplicate section skills")
	})

	t.Run("duplicate category", func(t *testing.T) {
		data, _, layout := loadSample(t)
		layout.SkillGroups[1].Categories = append(layout.SkillGroups[1].Categories, "frontend")

		errs, _ := ValidateLayout(data, layout)
		assertContains(t, errs, `category "frontend" is in both "Languages & Frameworks" and "Cloud & Data"`)
	})

	t.Run("uncovered category warns", func(t *testing.T) {
		data, _, layout := loadSample(t)
		layout.SkillGroups = []SkillGroup{layout.SkillGroups[0]}

		errs, warnings := ValidateLayout(data, layout)
		if len(errs) > 0 {
			t.Fatalf("errors: %v", errs)
		}
		assertContains(t, warnings, `skill category "cloud" is not in any skill group`)
	})

	t.Run("unknown summary variant", func(t *testing.T) {
		data, _, layout := loadSample(t)
		layout.SummaryVariant = "missing"

		errs, _ := ValidateLayout(data, layout)
		assertContains(t, errs, `unknown summary variant "missing"`)
	})
}

func TestApplicationValidation(t *testing.T) {
	t.Run("unknown include", func(t *testing.T) {
		data, app, _ := loadSample(t)
		app.Include.Projects = append(app.Include.Projects, "missing-project")

		errs, _ := ValidateApplication(data, app)
		assertContains(t, errs, "unknown project missing-project")
	})

	t.Run("duplicate include", func(t *testing.T) {
		data, app, _ := loadSample(t)
		app.Include.Skills = append(app.Include.Skills, "angular")

		errs, _ := ValidateApplication(data, app)
		assertContains(t, errs, "duplicate skill angular")
	})

	t.Run("achievement outside included projects", func(t *testing.T) {
		data, app, _ := loadSample(t)
		app.Include.Projects = []string{"clinical-scheduling"}
		app.Include.Achievements = []string{"consolidated-payments"}

		errs, _ := ValidateApplication(data, app)
		assertContains(t, errs, "achievement consolidated-payments belongs to project payments-reconciliation, which is not included")
	})
}

func TestValidateApplicationOverrides(t *testing.T) {
	data, app, _ := loadSample(t)
	blank := " "
	app.Include.Positions = []string{"tau-lead"}
	app.Include.Achievements = []string{"shipped-scheduling"}
	app.Overrides = Overrides{
		Summary: &blank,
		Responsibilities: map[string]string{
			"technical-direction": blank,
			"feature-delivery":    "A rewrite for an excluded position.",
			"missing":             "A rewrite for an unknown record.",
		},
		Achievements: map[string]string{"incident-response": "A rewrite for an excluded achievement."},
	}
	errs, _ := ValidateApplication(data, app)
	assertContains(t, errs, "overrides.summary must not be blank")
	assertContains(t, errs, `overrides.responsibilities["technical-direction"]: text must not be blank`)
	assertContains(t, errs, `overrides.responsibilities["feature-delivery"]: record is not included`)
	assertContains(t, errs, `overrides.responsibilities["missing"]: unknown record`)
	assertContains(t, errs, `overrides.achievements["incident-response"]: record is not included`)
}

func TestValidateEmptySummaryVariant(t *testing.T) {
	data, app, layout := loadSample(t)
	data.Profile.Profile.Summaries["blank"] = " \t"
	layout.SummaryVariant = "blank"
	app.SummaryVariant = "blank"

	layoutErrs, _ := ValidateLayout(data, layout)
	appErrs, _ := ValidateApplication(data, app)
	assertContains(t, layoutErrs, `empty summary variant "blank"`)
	assertContains(t, appErrs, `empty summary variant "blank"`)
}

func TestBuildViewSample(t *testing.T) {
	data, app, layout := loadSample(t)

	view, err := BuildView(data, app, layout)
	if err != nil {
		t.Fatalf("BuildView: %v", err)
	}

	if view.Name != "Alex Rivera" || view.Headline != "Lead Software Engineer" {
		t.Fatalf("header = %q, %q", view.Name, view.Headline)
	}
	if !strings.Contains(view.Summary, "technical direction") {
		t.Fatalf("summary = %q", view.Summary)
	}
	if len(view.Sections) != 7 {
		t.Fatalf("sections = %v", view.Sections)
	}

	if len(view.SkillGroups) != 4 {
		t.Fatalf("skill groups = %+v", view.SkillGroups)
	}
	if view.SkillGroups[0].Label != "Languages & Frameworks" || len(view.SkillGroups[0].Skills) != 5 {
		t.Fatalf("first skill group = %+v", view.SkillGroups[0])
	}

	if len(view.Employers) != 2 {
		t.Fatalf("employers = %+v", view.Employers)
	}
	if view.Employers[0].Name != "Tau Technologies" {
		t.Fatalf("first employer = %q", view.Employers[0].Name)
	}
	if len(view.Employers[0].Positions) != 2 {
		t.Fatalf("positions = %+v", view.Employers[0].Positions)
	}
	if view.Employers[0].Positions[0].ID != "tau-lead" {
		t.Fatalf("first position = %q", view.Employers[0].Positions[0].ID)
	}
	if len(view.Employers[0].Positions[0].Responsibilities) != 4 {
		t.Fatalf("responsibilities = %+v", view.Employers[0].Positions[0].Responsibilities)
	}
	if view.Employers[0].Positions[0].Responsibilities[0].ID != "technical-direction" {
		t.Fatalf("first responsibility = %+v", view.Employers[0].Positions[0].Responsibilities[0])
	}

	if len(view.Projects) != 3 {
		t.Fatalf("projects = %+v", view.Projects)
	}
	if view.Projects[0].Name != "Clinical Scheduling Platform" {
		t.Fatalf("first project = %q", view.Projects[0].Name)
	}
	if len(view.Projects[0].Skills) != 9 {
		t.Fatalf("project skills = %+v", view.Projects[0].Skills)
	}
	if len(view.Projects[0].Achievements) != 2 {
		t.Fatalf("project achievements = %+v", view.Projects[0].Achievements)
	}
	for _, achievement := range view.Projects[0].Achievements {
		if achievement.ID == "incident-response" {
			t.Fatal("unselected achievement appeared in the view")
		}
	}

	if len(view.Certifications) != 3 || len(view.Education) != 1 {
		t.Fatalf("certifications = %+v, education = %+v", view.Certifications, view.Education)
	}
}

func TestBuildViewIncludeOrder(t *testing.T) {
	data, app, layout := loadSample(t)
	app.Include.Projects = []string{"aid-tracking", "clinical-scheduling"}

	view, err := BuildView(data, app, layout)
	if err != nil {
		t.Fatalf("BuildView: %v", err)
	}

	if len(view.Projects) != 2 || view.Projects[0].ID != "aid-tracking" || view.Projects[1].ID != "clinical-scheduling" {
		t.Fatalf("projects = %+v", view.Projects)
	}
}

func TestBuildViewOrdersEmployersByVisiblePositions(t *testing.T) {
	data, app, layout := loadSample(t)
	app.Include.Positions = []string{"tau-senior", "pi-engineer"}
	data.Experience.Employers[1].Positions[0].Start = "2023-01"

	view, err := BuildView(data, app, layout)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Employers) != 2 || view.Employers[0].Name != "Pi Digital" {
		t.Errorf("employers = %+v, want Pi Digital first", view.Employers)
	}
}

func TestBuildViewEmptyIncludes(t *testing.T) {
	data, _, layout := loadSample(t)
	app := ApplicationFile{Layout: "default"}

	view, err := BuildView(data, app, layout)
	if err != nil {
		t.Fatalf("BuildView: %v", err)
	}

	if len(view.Employers) != 2 || len(view.Projects) != 3 || len(view.Certifications) != 3 {
		t.Fatalf("employers=%d projects=%d certifications=%d", len(view.Employers), len(view.Projects), len(view.Certifications))
	}
	if len(view.SkillGroups) != 4 {
		t.Fatalf("skill groups = %+v", view.SkillGroups)
	}
	for _, project := range view.Projects {
		if len(project.Achievements) != 0 {
			t.Errorf("project %s has achievements without an explicit selection", project.ID)
		}
	}
}

func TestBuildViewExplicitAchievement(t *testing.T) {
	data, app, layout := loadSample(t)
	app.Include.Achievements = []string{"incident-response"}
	errs, _ := ValidateApplication(data, app)
	if len(errs) != 0 {
		t.Fatalf("ValidateApplication: %v", errs)
	}

	view, err := BuildView(data, app, layout)
	if err != nil {
		t.Fatalf("BuildView: %v", err)
	}
	achievements := view.Projects[0].Achievements
	if len(achievements) != 1 || achievements[0].ID != "incident-response" {
		t.Fatalf("project achievements = %+v, want only incident-response", achievements)
	}
}

func TestBuildViewFlatSkills(t *testing.T) {
	data, app, layout := loadSample(t)
	layout.SkillGroups = nil

	view, err := BuildView(data, app, layout)
	if err != nil {
		t.Fatalf("BuildView: %v", err)
	}

	if len(view.SkillGroups) != 1 || view.SkillGroups[0].Label != "" {
		t.Fatalf("skill groups = %+v", view.SkillGroups)
	}
	if len(view.SkillGroups[0].Skills) != 12 {
		t.Fatalf("skills = %d", len(view.SkillGroups[0].Skills))
	}
}

func TestBuildViewOtherGroup(t *testing.T) {
	data, app, layout := loadSample(t)
	layout.SkillGroups = []SkillGroup{layout.SkillGroups[0], layout.SkillGroups[1], layout.SkillGroups[3]}

	view, err := BuildView(data, app, layout)
	if err != nil {
		t.Fatalf("BuildView: %v", err)
	}

	last := view.SkillGroups[len(view.SkillGroups)-1]
	if last.Label != "Other" {
		t.Fatalf("last group = %+v", last)
	}
	if len(last.Skills) != 1 || last.Skills[0].ID != "azure-ai" {
		t.Fatalf("other skills = %+v", last.Skills)
	}
}

func TestBuildViewSummaryOverride(t *testing.T) {
	data, app, layout := loadSample(t)
	app.SummaryVariant = "balanced"

	view, err := BuildView(data, app, layout)
	if err != nil {
		t.Fatalf("BuildView: %v", err)
	}

	if !strings.Contains(view.Summary, "healthcare, finance, and humanitarian") {
		t.Fatalf("summary = %q", view.Summary)
	}
}

func TestRenderApplicationOverrides(t *testing.T) {
	data, app, layout := loadSample(t)
	summary := "Tailored summary."
	app.SummaryVariant = "balanced"
	app.Overrides = Overrides{
		Summary:          &summary,
		Responsibilities: map[string]string{"technical-direction": "Tailored responsibility."},
		Achievements:     map[string]string{"shipped-scheduling": "Tailored achievement."},
	}
	if errs, _ := ValidateApplication(data, app); len(errs) != 0 {
		t.Fatalf("ValidateApplication: %v", errs)
	}
	view, err := BuildView(data, app, layout)
	if err != nil {
		t.Fatal(err)
	}
	md, err := RenderMarkdown(view)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{summary, "- Tailored responsibility.", "- Tailored achievement."} {
		if !strings.Contains(md, want) {
			t.Errorf("Markdown missing %q", want)
		}
	}
	achievement, _ := career.NewIndex(data).Achievement("shipped-scheduling")
	if view.Projects[0].Achievements[0].Statement != achievement.Statement ||
		achievement.ShortStatement == "Tailored achievement." {
		t.Fatal("override changed the full statement or original record")
	}
}

func TestBuildViewUnknownReference(t *testing.T) {
	data, app, layout := loadSample(t)
	data.Responsibilities.Responsibilities = data.Responsibilities.Responsibilities[1:]

	_, err := BuildView(data, app, layout)
	if err == nil || !strings.Contains(err.Error(), "unknown responsibility technical-direction") {
		t.Fatalf("error = %v", err)
	}
}

func TestBuildViewEmptySummaryVariant(t *testing.T) {
	data, app, layout := loadSample(t)
	app.SummaryVariant = ""
	layout.SummaryVariant = ""

	_, err := BuildView(data, app, layout)
	if err == nil || !strings.Contains(err.Error(), "no summary variant selected") {
		t.Fatalf("error = %v", err)
	}
}

func assertContains(t *testing.T, values []string, want string) {
	t.Helper()
	for _, value := range values {
		if strings.Contains(value, want) {
			return
		}
	}
	t.Fatalf("missing %q in:\n%s", want, strings.Join(values, "\n"))
}
