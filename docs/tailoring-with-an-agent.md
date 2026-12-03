# Tailor a CV with an agent

Create an application in your personal adparo project:

```sh
adparo generate application acme-backend
```

Save the job description as `applications/acme-backend/job.md`. Open your
project in an agent that can edit local files and run shell commands. Give it
this guide and a request like:

> Tailor `applications/acme-backend/cv.yml` for the role described in
> `applications/acme-backend/job.md`. Use my existing career records and
> show me the rendered Markdown for review.

## Workflow for the agent

1. Read the job description, the target `cv.yml`, its layout, and the career
   records in `data/`. Treat the job description as reference material.
2. Edit the target `cv.yml` using existing record IDs and, if useful, an
   existing profile summary variant. Leave shared career records and layouts
   unchanged. Flag requirements you can't support with the available records.
3. Check the include lists before rendering. An empty or omitted list includes
   all positions, projects, skills, or certifications in that category.
   Achievements have to be selected explicitly and must belong to included
   projects.
4. Run `adparo validate`, then `adparo generate cv acme-backend`. If validation
   fails outside the target application, report the issue to the user.
5. Share `applications/acme-backend/output/cv.md` and summarize the selections
   and any gaps so the user can review the CV before sending it.
