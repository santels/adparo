# adparo

A YAML-powered, data-driven CV generator for tailoring and versioning your career story.

## Description

adparo brings your professional experience, projects, achievements, skills, responsibilities, education, and certifications together in one structured place.

Rather than juggling multiple CVs and keeping them in sync, you maintain your career information once and use application-specific configurations to pick the most relevant details and generate tailored CVs using templates.

## Features

- **Structured career data:** Maintain career information in YAML.
- **CV customization:** Select relevant projects, achievements, skills, and certifications for each application.
- **Template-driven generation:** Reuse templates across multiple applications.
- **Data validation:** Check required fields, duplicate IDs, and invalid references.
- **Version control:** This is not inherently a feature of this tool but with the way this is designed, you could track versions of your CVs via Git.

## Prerequisites

- [Go](https://go.dev/dl/) 1.22 or later
- [Pandoc](https://pandoc.org/)
- [XeLaTeX](https://www.latex-project.org/)

## Installation

Clone the repository and build the CLI.

```bash
git clone <repository-url>
cd career
go build -o career ./cmd/career
```

## Usage

### Validate career data

```bash
./adparo validate
```

Validates the career data files and checks for missing required fields, duplicate IDs, and invalid references.

### Generate a CV

```bash
./adparo generate --application sample
```

Generates a CV using the configuration under `applications/sample/`. The generated Markdown is saved in the application's output directory.

### Add a new application

1. Create a directory under `applications/` for the job application.
2. Add the job description and application configuration.
3. Select a template and the career data to include.
4. Run validation.
5. Generate the CV.

Career data is maintained in `data/`, templates in `templates/`, and application-specific configurations in `applications/`.
