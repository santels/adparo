/*
Copyright © 2026 Andrew Santelices <dev@sntlcs.com>
*/
package cmd

import (
	"adparo/internal/cli"
	"adparo/internal/cli/generate"
	"adparo/internal/cli/setup"
	"adparo/internal/cli/validate"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var releaseVersion = "development"

var rootCmd = &cobra.Command{
	Use:   "adparo",
	Short: "Manage career data and generate tailored CVs",
	Long: `adparo is a command-line tool for managing structured career
information and generating tailored CVs.

It uses YAML files as the source of truth for professional
experience, projects, achievements, skills, education, and
certifications.

It provides commands to validate career data and generate CVs
using reusable layouts and application-specific configurations.`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().String(
		"root",
		"",
		"Project root (default: nearest ancestor containing data/profile.yml)",
	)

	rootCmd.AddCommand(generate.NewCommand())
	rootCmd.AddCommand(setup.NewCommand())
	rootCmd.AddCommand(validate.NewCommand())
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Show the CLI release and supported project format",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "CLI release: %s\nSupported project format: %s\n", releaseVersion, cli.SupportedProjectFormat)
			return err
		},
	})
}
