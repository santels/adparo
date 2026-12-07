# adparo

Generate tailored CVs in Markdown or PDF from YAML. Keep your career records in `data/`
and give each application its own layout and list of records to include.

The adparo repo contains the CLI and a [fictional sample CV](#validate-and-generate).
Run `adparo init` outside the adparo checkout to set up a separate Git repo
for your own career records, layouts, and application files.

## Get started

[Install the CLI](#installation), then run these commands from a directory
outside any existing Git repo:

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

Commit your CV files in the new repo as you update them. If the directory
already belongs to a Git repo, `init` skips Git setup. Run `adparo init --skip-git`
if you want to skip that step or don't have Git installed.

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

With [Go](https://go.dev/dl/) 1.27.3 or later, build from the root of the adparo
checkout. This puts the binary at `generator/adparo` so you can try the sample:

```bash
go -C generator build -o adparo .
```

To use the `adparo` command from your own CV repo, install it from the adparo
checkout:

```sh
go -C generator install .
```

Go installs `adparo` to `GOBIN`, or `GOPATH/bin` if `GOBIN` is unset. Make sure that directory is on your `PATH`.

Run `adparo version` to see the CLI release and the project format it supports.
Local builds report `development`.

## Structure

The adparo checkout has sample versions of these files. Its `generator/`
directory contains the Go CLI, its built-in template, and the PDF renderer.

| Path                         | What it contains                                                                                       |
| ---------------------------- | ------------------------------------------------------------------------------------------------------ |
| `.adparorc`                  | The format version of your CV project files.                                                           |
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

Career records reference each other by ID. adparo derives reverse links from those references.
Use short, readable slugs for new IDs, such as `clinical-scheduling`.

### Project format version

`.adparorc` records the format your career records, layouts, application files,
and custom templates use. CLI releases have their own version numbers.
Several CLI releases can support the same project format.

Commit `.adparorc` alongside your CV files. It contains one version, such as
`1.0.0`. If the file is missing, adparo assumes `1.0.0`. Rerun `adparo init`
to add it without changing your CV files.

The CLI checks the version before running `init`, `validate`, or either
`generate` command. The major version must match, and your project's minor
version can't be higher than the one the CLI supports. Patch differences
don't matter. If adparo reports a mismatch, use a CLI that supports your
project format.

Installing a newer CLI doesn't change your project format. When you start
using a feature that requires a newer format, update `.adparorc` in the same
commit as the affected files.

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

Run `adparo` from your own CV repo. Examples that use `./generator/adparo`
run from the adparo checkout against `applications/sample/`.

### Validate and generate

To try the sample, [build the CLI](#installation) and run these commands from
the root of the adparo checkout:

```bash
./generator/adparo validate
./generator/adparo generate cv sample
```

In your own CV repo, use `adparo validate` to check required fields, IDs,
references, dates, layouts, and include lists. Pass your application name to
`adparo generate cv` to write the CV to `applications/<name>/output/`.

The default is Markdown (`md`). Use `--format` or `-f` for PDF (`pdf`) or
both formats.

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
You can replace a responsibility statement or the short achievement statement
used by the built-in CV. If you leave out an override, adparo uses the wording
from your career records. Override text can't be blank, and each statement must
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

The layout's `sections` list sets the order and decides which blocks run.
Each block receives the assembled CV data. The
[built-in template](generator/internal/cv/default.tmpl) lists the blocks and
fields and supplies a block for any section you don't override. Each override
needs a body and cannot call another template.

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
