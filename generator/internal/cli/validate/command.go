package validate

import (
	"adparo/internal/career"
	"adparo/internal/cli"
	"adparo/internal/cv"
	"fmt"

	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:          "validate",
		Aliases:      []string{"v"},
		SilenceUsage: true,
		Short:        "Validate career data, layouts, and applications",
		Long: `Validate all career data files, layouts, and application
configurations.

Checks required fields, record IDs, references between records,
allowed values, dates, layout sections and skill groups, and
application include lists. Warnings are reported without failing;
errors exit with a non-zero status.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := cli.ResolveRoot(cmd)
			if err != nil {
				return err
			}

			data, err := career.LoadData(root)
			if err != nil {
				return err
			}

			errs := career.Validate(data)
			var warnings []string

			layouts, err := cv.LoadLayouts(root)
			if err != nil {
				return err
			}

			layoutsByName := map[string]cv.LayoutFile{}
			for _, source := range layouts {
				layoutsByName[source.Name] = source.File

				layoutErrs, layoutWarnings := cv.ValidateLayout(data, source.File)
				for _, msg := range layoutErrs {
					errs = append(errs, "layout "+source.Name+": "+msg)
				}
				for _, msg := range layoutWarnings {
					warnings = append(warnings, "layout "+source.Name+": "+msg)
				}
			}

			applications, err := cv.LoadApplications(root)
			if err != nil {
				return err
			}

			for _, source := range applications {
				if _, ok := layoutsByName[source.File.Layout]; !ok {
					errs = append(errs, fmt.Sprintf(
						"application %s: unknown layout %q",
						source.Name, source.File.Layout,
					))
					continue
				}

				appErrs, appWarnings := cv.ValidateApplication(data, source.File)
				for _, msg := range appErrs {
					errs = append(errs, "application "+source.Name+": "+msg)
				}
				for _, msg := range appWarnings {
					warnings = append(warnings, "application "+source.Name+": "+msg)
				}
			}

			for _, warning := range warnings {
				cmd.PrintErrf("WARNING: %s\n", warning)
			}

			if len(errs) > 0 {
				for _, validationErr := range errs {
					cmd.PrintErrf("ERROR: %s\n", validationErr)
				}

				return fmt.Errorf("validation failed with %d error(s)", len(errs))
			}

			cmd.Println("Validation passed!")
			return nil
		},
	}
}
