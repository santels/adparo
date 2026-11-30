package validate

import (
	"adparo/internal/career"
	"fmt"

	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Validate career data and configuration",
		Long: `Validate all career data files, templates, and application
configurations.

Checks required fields, record IDs, references between records,
allowed values, and date consistency. Reports validation errors
and exits with a non-zero status if any errors are found.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := career.LoadData("..")
			if err != nil {
				return err
			}

			if errs := career.Validate(data); len(errs) > 0 {
				for _, validationErr := range errs {
					cmd.PrintErrf("ERROR: %s\n", validationErr)
				}

				return fmt.Errorf("validation failed with %d error(s)", len(errs))
			}

			cmd.Println("Validation passed.")
			return nil
		},
	}
}
