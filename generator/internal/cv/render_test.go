package cv

import (
	"adparo/internal/career"
	"strings"
	"testing"
)

func renderView(sections ...string) View {
	return View{
		Name:     "Alex Rivera",
		Headline: "Lead Software Engineer",
		Location: "Metro Manila",
		Summary:  "A summary.",
		Contact:  career.Contact{Email: "alex@example.com"},
		Sections: sections,
		SkillGroups: []SkillGroupView{
			{Label: "Cloud", Skills: []career.Skill{{Name: "Azure"}, {Name: "Azure SQL"}}},
		},
		Projects: []ProjectView{
			{
				Name:        "Clinical Scheduling Platform",
				Role:        "Technical Lead",
				Description: "Rebuilt scheduling.",
				Skills:      []career.Skill{{Name: "Angular"}},
				Achievements: []career.Achievement{
					{ShortStatement: "Led delivery."},
				},
			},
		},
		Certifications: []career.Certification{{Name: "Azure Fundamentals", Issuer: "Microsoft"}},
	}
}

func TestRenderHonoursSectionOrder(t *testing.T) {
	out, err := RenderMarkdown(renderView(SectionCertifications, SectionHeader))
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}

	certifications := strings.Index(out, "## CERTIFICATIONS")
	header := strings.Index(out, "# Alex Rivera")
	if certifications == -1 || header == -1 {
		t.Fatalf("missing sections:\n%s", out)
	}
	if certifications > header {
		t.Fatalf("certifications should come first:\n%s", out)
	}
}

func TestRenderCustomSectionsFollowLayout(t *testing.T) {
	view := renderView(SectionSummary, SectionHeader, SectionCertifications)
	source := `{{define "certifications"}}My certifications
{{end}}
{{define "projects"}}Unused projects
{{end}}
{{define "summary"}}My summary: {{.Summary}}
{{end}}`

	out, err := RenderMarkdownWithTemplate(view, source)
	if err != nil {
		t.Fatal(err)
	}
	header, err := RenderMarkdown(renderView(SectionHeader))
	if err != nil {
		t.Fatal(err)
	}
	want := "My summary: A summary.\n" + header + "My certifications\n"
	if out != want {
		t.Errorf("rendered %q, want %q", out, want)
	}
}

func TestRenderRejectsInvalidCustomTemplate(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{name: "document body", source: "{{.Name}}", want: "only named section definitions"},
		{name: "unknown section", source: `{{define "typo"}}## Typo{{end}}`, want: `unknown template section "typo"`},
		{name: "empty file", source: " \n", want: "define at least one section"},
		{name: "invalid syntax", source: `{{define "header"}}`, want: "parse section definitions"},
		{
			name:   "comment-only override",
			source: `{{define "header"}} {{/* placeholder */}} {{end}}`,
			want:   `template section "header" is empty`,
		},
		{
			name:   "call to an excluded section",
			source: `{{define "header"}}{{template "projects" .}}{{end}}`,
			want:   `template section "header" cannot call template "projects"`,
		},
		{
			name:   "nested undefined call in an excluded override",
			source: `{{define "projects"}}{{with .Projects}}Projects{{else}}{{template "missing" .}}{{end}}{{end}}`,
			want:   `template section "projects" cannot call template "missing"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := RenderMarkdownWithTemplate(renderView(SectionHeader), tt.source)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestRenderUnknownSection(t *testing.T) {
	_, err := RenderMarkdown(renderView("missing"))
	if err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("error = %v", err)
	}
}

func TestRenderGroupedSkills(t *testing.T) {
	out, err := RenderMarkdown(renderView(SectionSkills))
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}

	if !strings.Contains(out, "**Cloud:** Azure, Azure SQL") {
		t.Fatalf("grouped skills missing:\n%s", out)
	}
}

func TestRenderFlatSkills(t *testing.T) {
	view := renderView(SectionSkills)
	view.SkillGroups = []SkillGroupView{{Skills: []career.Skill{{Name: "Azure"}, {Name: "Azure SQL"}}}}

	out, err := RenderMarkdown(view)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}

	if !strings.Contains(out, "- Azure\n- Azure SQL") {
		t.Fatalf("flat skills missing:\n%s", out)
	}
}

func TestRenderProjects(t *testing.T) {
	out, err := RenderMarkdown(renderView(SectionProjects))
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}

	for _, want := range []string{
		"### Clinical Scheduling Platform",
		"*Technical Lead*",
		"Rebuilt scheduling.",
		"**Skills:** Angular",
		"- Led delivery.",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
}

func TestRenderExperience(t *testing.T) {
	end := "2024-06"
	view := renderView(SectionExperience)
	view.Employers = []EmployerView{
		{
			Name:     "Northwind Technologies",
			Location: "Metro Manila",
			Positions: []PositionView{
				{Title: "Lead Software Engineer", Start: "2024-07", Responsibilities: []career.Responsibility{{Statement: "Set direction."}}},
				{Title: "Senior Software Engineer", Start: "2021-03", End: &end, Responsibilities: []career.Responsibility{{Statement: "Shipped features."}}},
			},
		},
	}

	out, err := RenderMarkdown(view)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}

	for _, want := range []string{
		"## WORK EXPERIENCE",
		"### Northwind Technologies",
		"**Lead Software Engineer** (2024-07–Present)",
		"- Set direction.",
		"**Senior Software Engineer** (2021-03–2024-06)",
		"- Shipped features.",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
}
