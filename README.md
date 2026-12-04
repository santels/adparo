# adparo

Generate tailored CVs in Markdown or PDF from YAML. Keep your career records in `data/`
and give each application its own layout and list of records to include.

## Get started

[Generate the sample CV](#validate-and-generate) using the fictional records
in this repo. To make your own CV, [install the CLI](#installation) and start
in a separate directory:

```sh
mkdir my-cv
cd my-cv
adparo init
# Edit your name, headline, and balanced summary in data/profile.yml.
adparo generate application first-cv
adparo generate cv first-cv
```

Open `applications/first-cv/output/cv.md`. `init` creates starter YAML, a default
layout, and editor schemas. It leaves existing files alone, so you can rerun it
to fill in missing files.

If the directory isn't already in a Git repository, `init` creates one. Run
`adparo init --skip-git` if you don't have Git or don't want a repository.

To add a job, replace `employers: []` in `data/experience.yml` with an entry
like this, keeping the schema comment at the top:

```yaml
employers:
  - id: example-co
    name: Example Company
    positions:
      - id: example-engineer
        title: Software Engineer
        start: "2024-07"
```

Set `end` to a `YYYY-MM` date for a past role. You can leave projects, skills,
and other lists empty while you put together your first CV.

## Installation

With [Go](https://go.dev/dl/) 1.27.3 or later, build from the project root:

```bash
go -C generator build -o adparo .
```

To install the CLI, run this from the project root:

```sh
go -C generator install .
```

Go installs `adparo` to `GOBIN`, or `GOPATH/bin` if `GOBIN` is unset. Make sure that directory is on your `PATH`.

## Structure

| Path                         | What it contains                                                                                       |
| ---------------------------- | ------------------------------------------------------------------------------------------------------ |
| `data/profile.yml`           | Set your name, location, headline, contact details, and summary variants.                              |
| `data/experience.yml`        | List employers and dated positions, with IDs for each position's responsibilities and projects.        |
| `data/responsibilities.yml`  | Describe the responsibilities that positions can reference.                                            |
| `data/projects.yml`          | Describe each project and your role, and link its skills and achievements by ID.                       |
| `data/achievements.yml`      | Record project accomplishments in full and short versions, with optional references to project skills. |
| `data/skills.yml`            | Name your skills and assign categories for grouping them on a CV.                                      |
| `data/education.yml`         | List degrees, institutions, fields of study, and graduation years.                                     |
| `data/certifications.yml`    | List certifications and their issuers.                                                                 |
| `layouts/<name>.yml`         | The sections to render, their order, the summary variant, and skill groups.                            |
| `applications/<name>/cv.yml` | The layout and records to include in one application.                                                  |
| `templates/<filename>`       | Optional section overrides for both output formats.                                                    |
| `generator/`                 | The Go CLI, its built-in template, and PDF renderer.                                                   |

Career records reference each other by ID. adparo derives reverse links from those references.
Use short, readable slugs for new IDs, such as `clinical-scheduling`.

### Editor validation

Starter YAML and application files have schema directives for editor completion
and diagnostics. In Neovim, attach `yamlls` to YAML buffers. In VS Code, install
the Red Hat YAML extension. Run `adparo init` in an existing project if it is
missing the local `schemas/` directory.

If you create a layout or application by hand in your project, add its directive
at the top of the file:

```yaml
# In layouts/<name>.yml:
# yaml-language-server: $schema=../schemas/layout.schema.json

# In applications/<name>/cv.yml:
# yaml-language-server: $schema=../../schemas/application.schema.json
```

Run `adparo validate` to check references, date ordering, and other rules
that span records or files.

## Usage

### Validate and generate

From the project root:

```bash
./generator/adparo validate
./generator/adparo generate cv sample
```

`validate` checks required fields, IDs, references, dates, layouts, and include
lists. `generate cv` writes to `applications/<name>/output/`.

`generate cv` writes Markdown (`md`) by default. Use `--format` or `-f`
to choose PDF (`pdf`) or generate both formats.

| Command                                               | Output               |
| ----------------------------------------------------- | -------------------- |
| `./generator/adparo generate cv sample`               | `cv.md`              |
| `./generator/adparo generate cv sample --format pdf`  | `cv.pdf`             |
| `./generator/adparo generate cv sample --format both` | `cv.md` and `cv.pdf` |

PDFs use a single-column A4 layout with embedded fonts. The renderer runs
without external tools. It preserves line breaks, wraps long lines, and adds
pages as needed.

`validate` and both `generate` subcommands look for `data/profile.yml` in your
working directory and its parents. `init` uses the current directory. Pass
`--root /path/to/my-cv` to target an existing directory explicitly.

### Add an application

1. Run `adparo generate application acme-backend` to create
   `applications/acme-backend/cv.yml`. The command reports an error if the
   configuration already exists.
2. Edit `cv.yml` to choose a layout, override the summary variant, or select
   records for this role.
3. Run `adparo validate`, then `adparo generate cv acme-backend`.

An empty include list means "all" for positions, projects, skills, and
certifications. To include an achievement, list it under `include.achievements`
and include its project. If you omit that list or leave it empty, the CV
has no achievements.

### Tailor wording for an application

Put wording specific to a role in its `cv.yml`:

```yaml
overrides:
  summary: "Lead software engineer with experience delivering clinical software."
  responsibilities:
    technical-direction: "Set technical direction for the engineering team."
  achievements:
    shipped-scheduling: "Led delivery of a clinical scheduling platform."
```

The summary override takes precedence over the selected summary variant.
Responsibility overrides replace the statement; achievement overrides replace
the short statement used by the built-in CV. Omitted overrides use the career
records as written. Override text must be non-blank, and each statement must
refer to an included record. Review rewrites against the shared career records
before sending the CV.

### Group skills in a layout

Use `skill_groups` to choose which categories appear under each label:

```yaml
skill_groups:
  - label: Languages & Frameworks
    categories: [frontend, backend]
```

Skills in categories you leave out go into `Other`, and `validate` warns you
about those categories.

### Use a custom render template

Save named Go text template definitions in `templates/` to override sections.
For example, save this as `templates/compact.tmpl`:

```gotemplate
{{define "summary"}}## Summary
{{.Summary}}

{{end}}
```

```bash
./generator/adparo generate cv sample --template compact.tmpl
```

The layout's `sections` list controls which blocks run and in what order. Each
block receives the assembled CV data. See the
[built-in template](generator/internal/cv/default.tmpl) for the available blocks
and fields. If you leave a section out of your template, adparo uses the
built-in block for it. Each override needs a body and cannot call another
template.

Both formats use the same rendered Markdown. The PDF renderer supports headings,
paragraphs, bold, emphasis, bullet lists, links, and dividers. It reports
unsupported constructs such as tables, images, and raw HTML.

## Skills

Install these skills using your agent's instructions, or copy them into its
skill directory.

- [`import-career-data`](skills/import-career-data/SKILL.md) maps a
  résumé or career notes into your YAML. For example: "Use
  `import-career-data` to import `career-notes.md`. Ask me about missing or
  conflicting details."
- [`tailor-cv`](skills/tailor-cv/SKILL.md) selects existing records
  for a job description and previews the CV. For example: "Use `tailor-cv`
  for application `acme-backend` and `applications/acme-backend/job.md`."

Review imported records and rendered CVs before sending them.
