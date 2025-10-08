package cmd

import (
	"fmt"

	"github.com/alfariiizi/vandor-cli/internal/errors"
	"github.com/alfariiizi/vandor-cli/internal/manifest"
	"github.com/alfariiizi/vandor-cli/internal/ui"
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate the vandor.yaml manifest",
	Long: `Validate the vandor.yaml manifest for correctness and consistency.

This command checks:
  - Manifest version compatibility
  - Required fields presence
  - Format validation (naming conventions, timestamps, etc.)
  - Duplicate detection (domains, packages, components)
  - Anti-pattern warnings (table-based domains)
  - Dependency conflicts

The validator provides detailed error messages and warnings to help you fix
any issues with your project manifest.`,
	Example: `  # Validate current project manifest
  vandor validate

  # Validate with detailed output
  vandor validate --verbose

  # Show validation warnings only
  vandor validate --warnings-only`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runValidate(); err != nil {
			er(err)
		}
	},
}

var (
	warningsOnly bool
)

func init() {
	rootCmd.AddCommand(validateCmd)

	validateCmd.Flags().BoolVar(&warningsOnly, "warnings-only", false, "Show only warnings, not errors")
}

func runValidate() error {
	// Load manifest
	output.Verbose("Loading manifest from project root...")
	m, err := manifest.LoadFromProjectRoot()
	if err != nil {
		return err
	}

	output.Verbosef("Loaded manifest: %s (version %s)", m.Project.Name, m.Version)
	output.Section("Validation Results")

	// Validate manifest
	result := m.Validate()

	// Check for conflicts
	conflicts := m.DetectConflicts()

	// Check compatibility
	compatibility := manifest.CheckCompatibility(m, BuildVersion)

	// Display validation errors
	if len(result.Errors) > 0 && !warningsOnly {
		output.Subsection("Errors")
		for _, err := range result.Errors {
			output.Error(fmt.Sprintf("%s: %s", err.Field, err.Message))
		}
		fmt.Println()
	}

	// Display validation warnings
	if len(result.Warnings) > 0 {
		output.Subsection("Warnings")
		for _, warning := range result.Warnings {
			output.Warning(warning)
		}
		fmt.Println()
	}

	// Display conflicts
	if len(conflicts) > 0 {
		output.Subsection("Conflicts")
		for _, conflict := range conflicts {
			output.Warning(conflict)
		}
		fmt.Println()
	}

	// Display compatibility warnings
	if len(compatibility) > 0 {
		output.Subsection("Compatibility")
		for _, warning := range compatibility {
			output.Warning(warning)
		}
		fmt.Println()
	}

	// Summary
	if result.Valid && len(conflicts) == 0 {
		output.Success("Manifest is valid!")

		if len(result.Warnings) > 0 || len(compatibility) > 0 {
			warningCount := len(result.Warnings) + len(compatibility)
			output.Info(fmt.Sprintf("%d warning(s) found - consider reviewing them", warningCount))
		} else {
			output.Info("No warnings found")
		}

		// Display summary if verbose
		if output.IsVerbose() {
			output.Subsection("Manifest Summary")
			summary := m.GetSummary()
			output.Print(summary.String())
		}

		return nil
	}

	// Validation failed
	if len(result.Errors) > 0 {
		errCount := len(result.Errors)
		warnCount := len(result.Warnings) + len(conflicts) + len(compatibility)

		return errors.New(errors.ErrCodeValidation,
			fmt.Sprintf("Manifest validation failed: %d error(s), %d warning(s)", errCount, warnCount)).
			WithSuggestion("Fix the validation errors listed above").
			WithSuggestion("Check vandor.yaml for syntax errors").
			WithSuggestion("Ensure all required fields are present")
	}

	if len(conflicts) > 0 {
		return errors.New(errors.ErrCodeConflict,
			fmt.Sprintf("Manifest has %d conflict(s)", len(conflicts))).
			WithSuggestion("Resolve duplicate domains or packages").
			WithSuggestion("Check for duplicate component definitions")
	}

	return nil
}
