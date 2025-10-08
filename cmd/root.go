package cmd

import (
	"fmt"
	"os"

	"github.com/alfariiizi/vandor-cli/internal/errors"
	"github.com/alfariiizi/vandor-cli/internal/ui"
	"github.com/spf13/cobra"
)

// Version information set by main package
var (
	BuildVersion = "dev"
	BuildCommit  = "none"
	BuildDate    = "unknown"
)

// Global flags
var (
	verboseFlag bool
	quietFlag   bool
	debugFlag   bool
	formatFlag  string
)

// Global output handler
var output = ui.NewOutput()

var rootCmd = &cobra.Command{
	Use:   "vandor",
	Short: "Vandor CLI - A code generation and package management tool",
	Long: `Vandor CLI is a powerful tool for managing Go projects with hexagonal architecture.
It provides code generation, package management, and TUI interfaces for streamlined development.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Set verbosity level
		if debugFlag {
			output.SetVerbosity(ui.VerbosityDebug)
		} else if verboseFlag {
			output.SetVerbosity(ui.VerbosityVerbose)
		} else if quietFlag {
			output.SetVerbosity(ui.VerbosityQuiet)
		}

		// Set output format
		switch formatFlag {
		case "json":
			output.SetFormat(ui.FormatJSON)
		case "table":
			output.SetFormat(ui.FormatTable)
		default:
			output.SetFormat(ui.FormatPlain)
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().BoolVarP(&verboseFlag, "verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().BoolVarP(&quietFlag, "quiet", "q", false, "Suppress non-essential output")
	rootCmd.PersistentFlags().BoolVar(&debugFlag, "debug", false, "Enable debug output")
	rootCmd.PersistentFlags().StringVarP(&formatFlag, "format", "f", "plain", "Output format (plain, json, table)")
}

func initConfig() {
	// Config initialization will be handled here
}

// er handles errors and exits - maintains backward compatibility
func er(msg interface{}) {
	handleError(msg)
	os.Exit(1)
}

// handleError handles different error types and displays them appropriately
func handleError(msg interface{}) {
	switch err := msg.(type) {
	case *errors.VandorError:
		// Structured Vandor error
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Message)

		if err.Details != "" {
			fmt.Fprintf(os.Stderr, "\n%s\n", err.Details)
		}

		if len(err.Suggestions) > 0 {
			fmt.Fprintf(os.Stderr, "\nSuggestions:\n")
			for _, suggestion := range err.Suggestions {
				fmt.Fprintf(os.Stderr, "  • %s\n", suggestion)
			}
		}

		if err.Cause != nil && debugFlag {
			fmt.Fprintf(os.Stderr, "\nCause: %v\n", err.Cause)
		}

	case error:
		// Standard error
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())

	default:
		// Other types (string, etc.)
		fmt.Fprintf(os.Stderr, "Error: %s\n", msg)
	}
}

// printError is a convenience function for printing errors without exiting
func printError(msg interface{}) {
	handleError(msg)
}

// SetVersionInfo sets build-time version information
func SetVersionInfo(version, commit, date string) {
	BuildVersion = version
	BuildCommit = commit
	BuildDate = date
}
