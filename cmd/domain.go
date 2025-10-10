package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/alfariiizi/vandor-cli/internal/discovery"
	"github.com/alfariiizi/vandor-cli/internal/theme"
)

var (
	// Flags for domain command
	domainTables      []string
	domainDescription string
	domainValidate    bool
)

var domainCmd = &cobra.Command{
	Use:   "domain",
	Short: "Domain management commands",
	Long:  `Commands for creating, discovering, and managing domains`,
}

var discoverDomainsCmd = &cobra.Command{
	Use:   "discover",
	Short: "Discover domain suggestions from database tables",
	Long: `Analyze database tables and suggest domain groupings based on:
  - Known business patterns (identity, catalog, order, etc.)
  - Table name prefixes
  - Foreign key relationships

Examples:
  vandor domain discover --tables=users,sessions,profiles
  vandor domain discover --tables=products,categories,orders,order_items`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runDiscoverDomains(); err != nil {
			er(err)
		}
	},
}

var validateDomainCmd = &cobra.Command{
	Use:   "validate [domain-name]",
	Short: "Validate domain design and get suggestions",
	Long: `Validate a domain definition against best practices and get improvement suggestions.

This command checks for common anti-patterns:
  - Single table domains
  - Table-named domains
  - CRUD-centric naming
  - Overly large domains`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if err := runValidateDomain(args[0]); err != nil {
			er(err)
		}
	},
}

func init() {
	rootCmd.AddCommand(domainCmd)

	// Add subcommands
	domainCmd.AddCommand(discoverDomainsCmd)
	domainCmd.AddCommand(validateDomainCmd)

	// Flags for discover
	discoverDomainsCmd.Flags().StringSliceVar(&domainTables, "tables", []string{}, "List of database tables to analyze")
	discoverDomainsCmd.MarkFlagRequired("tables")

	// Flags for validate
	validateDomainCmd.Flags().StringSliceVar(&domainTables, "tables", []string{}, "Tables in this domain")
	validateDomainCmd.MarkFlagRequired("tables")
}

// runDiscoverDomains discovers domain suggestions
func runDiscoverDomains() error {
	styles := theme.GetCurrentStyles()

	fmt.Println(styles.Title.Render("🔍 Discovering Domain Suggestions"))
	fmt.Println()

	if len(domainTables) == 0 {
		return fmt.Errorf("no tables provided - use --tables flag")
	}

	fmt.Println(styles.Info.Render(fmt.Sprintf("Analyzing %d tables...", len(domainTables))))
	fmt.Println()

	// Run discovery
	opts := discovery.DiscoveryOptions{
		Tables:        domainTables,
		MinConfidence: 0.5,
		MaxDomains:    10,
		UsePatterns:   true,
		UseHeuristics: true,
	}

	suggestions := discovery.DiscoverDomains(opts)

	if len(suggestions) == 0 {
		fmt.Println(styles.Warning.Render("No domain suggestions found"))
		fmt.Println(styles.Info.Render("💡 Consider creating domains manually based on business capabilities"))
		return nil
	}

	// Display suggestions
	fmt.Println(styles.Success.Render(fmt.Sprintf("Found %d domain suggestions:", len(suggestions))))
	fmt.Println()

	for i, suggestion := range suggestions {
		// Header
		confidence := fmt.Sprintf("%.0f%% confidence", suggestion.Confidence*100)
		fmt.Println(styles.SelectedItem.Render(fmt.Sprintf("%d. %s (%s)", i+1, suggestion.DisplayName, confidence)))

		// Description
		fmt.Println(styles.Item.Render(fmt.Sprintf("   Name: %s", suggestion.Name)))
		fmt.Println(styles.Item.Render(fmt.Sprintf("   Description: %s", suggestion.Description)))

		// Tables
		fmt.Println(styles.Item.Render(fmt.Sprintf("   Tables (%d): %s", len(suggestion.Tables), strings.Join(suggestion.Tables, ", "))))

		// Reason
		fmt.Println(styles.Help.Render(fmt.Sprintf("   Reason: %s", suggestion.Reason)))

		fmt.Println()
	}

	// Show command to create
	fmt.Println(styles.Info.Render("💡 To create a suggested domain:"))
	if len(suggestions) > 0 {
		firstSuggestion := suggestions[0]
		tablesFlag := strings.Join(firstSuggestion.Tables, ",")
		fmt.Println(styles.Item.Render(fmt.Sprintf("   vandor domain add %s --tables=%s", firstSuggestion.Name, tablesFlag)))
	}

	return nil
}

// runValidateDomain validates a domain definition
func runValidateDomain(domainName string) error {
	styles := theme.GetCurrentStyles()

	fmt.Println(styles.Title.Render("✅ Validating Domain"))
	fmt.Println()

	if len(domainTables) == 0 {
		return fmt.Errorf("no tables provided - use --tables flag")
	}

	fmt.Println(styles.Item.Render(fmt.Sprintf("Domain: %s", domainName)))
	fmt.Println(styles.Item.Render(fmt.Sprintf("Tables: %s", strings.Join(domainTables, ", "))))
	fmt.Println()

	// Validate
	result := discovery.ValidateDomain(domainName, domainTables)

	// Show result
	if result.IsValid && len(result.Warnings) == 0 {
		fmt.Println(styles.Success.Render("✅ Domain looks good!"))
	} else {
		if !result.IsValid {
			fmt.Println(styles.Error.Render("❌ Domain validation failed"))
		}

		// Show warnings
		if len(result.Warnings) > 0 {
			fmt.Println()
			fmt.Println(styles.Warning.Render("⚠️  Warnings:"))
			for _, warning := range result.Warnings {
				fmt.Println(styles.Item.Render(fmt.Sprintf("  %s", warning)))
			}
		}

		// Show suggestions
		if len(result.Suggestions) > 0 {
			fmt.Println()
			fmt.Println(styles.Info.Render("💡 Suggestions:"))
			for _, suggestion := range result.Suggestions {
				fmt.Println(styles.Item.Render(fmt.Sprintf("  %s", suggestion)))
			}
		}
	}

	// Get improvement suggestions
	improvements := discovery.SuggestImprovements(domainName, domainTables)
	if len(improvements) > 0 {
		fmt.Println()
		fmt.Println(styles.Info.Render("🔧 Improvement Ideas:"))
		for _, improvement := range improvements {
			fmt.Println(styles.Item.Render(fmt.Sprintf("  %s", improvement)))
		}
	}

	return nil
}
