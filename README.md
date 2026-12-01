# adparo

Generate tailored CVs in Markdown or PDF from YAML. Keep your career records in `data/`
and give each application its own layout and list of records to include.

## Get started

Start with the [sample application](applications/sample/cv.yml), which uses the
fictional career records in `data/`. [Build the CLI](#installation) and
[generate the sample CV](#validate-and-generate) to see how the files fit together.

## Installation

With [Go](https://go.dev/dl/) 1.27.3 or later, build from the project root:

```bash
go -C generator build -o adparo .
```

If you prefer to install, from the project root:

```sh
cd generator
go install .
```

Go installs `adparo` to `GOBIN`, or `GOPATH/bin` if `GOBIN` is unset. Make sure that directory is on your `PATH`.

## Structure

The `yaml` files here contain sample data. Feel free to change it based on your own career records.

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

### Editor validation

JSON Schemas in `schemas/` describe the YAML data, layouts, and application
files. Each example YAML file has a schema directive that associates it with
its schema. Editors configured with the Red Hat YAML language server (including
Neovim and VS Code) can use these directives for completion and feedback.

When creating a layout or application, include the appropriate directive at
the top of the file:

```yaml
# In layouts/<name>.yml:
# yaml-language-server: $schema=../schemas/layout.schema.json

# In applications/<name>/cv.yml:
# yaml-language-server: $schema=../../schemas/application.schema.json
```

This is _NOT_ required, but it's helpful. The important thing is that you run
`adparo validate` to validate the references, date ordering, and other rules involving multiple records or files. Keep the schemas aligned with the Go types and validators when changing the format.

## Usage

### Validate and generate

From the project root:

```bash
./generator/adparo validate
./generator/adparo generate --application sample
```

`validate` checks required fields, IDs, references, dates, layouts, and include
lists. `generate` writes to `applications/<name>/output/`.

| Command                                                          | Output               |
| ---------------------------------------------------------------- | -------------------- |
| `./generator/adparo generate --application sample`               | `cv.md`              |
| `./generator/adparo generate --application sample --format pdf`  | `cv.pdf`             |
| `./generator/adparo generate --application sample --format both` | `cv.md` and `cv.pdf` |

PDF output uses a single-column A4 style with embedded fonts and needs no
external tools at runtime. It preserves line breaks, wraps long lines, and
flows onto additional pages.

Both commands look for `data/profile.yml` in your working directory and its
parents. Run them from any project subdirectory, or pass `--root /path/to/adparo`
to pick a project explicitly.

### Add an application

1. Create `applications/<name>/cv.yml`.
2. Choose a `layout`, optionally override `summary_variant`, and list the records to include.
3. Run `validate`, then `generate --application <name>`.

An empty include list means "all" for positions, projects, skills, and
certifications. Achievements must be listed under `include.achievements` and
belong to an included project. An omitted or empty list renders no achievements.

### Group skills in a layout

Set `skill_groups` in a layout to group skills by category:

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
./generator/adparo generate --application sample --template compact.tmpl
```

The layout's `sections` list controls which blocks run and in what order. Each
block receives the assembled CV data. See the
[built-in template](generator/internal/cv/default.tmpl) for the available blocks
and fields. adparo uses the built-in block for any section you leave out.
Each override needs a body and cannot call another template.

Both formats use the same rendered Markdown. The PDF renderer supports headings,
paragraphs, bold, emphasis, bullet lists, links, and dividers. It reports
unsupported constructs such as tables, images, and raw HTML. PDF links support
`http`, `https`, and `mailto` targets; bare web domains are treated as HTTPS.

### Run the tests

```bash
cd generator
go test ./...
```
