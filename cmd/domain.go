package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/alfariiizi/vandor-cli/internal/discovery"
	"github.com/alfariiizi/vandor-cli/internal/generators"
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

var addDomainCmd = &cobra.Command{
	Use:   "add [domain-name]",
	Short: "Add a new domain to the project",
	Long: `Create a new domain with hexagonal architecture structure.

The domain name should represent a business capability, not a database table.
Examples: identity, catalog, order, billing

Good domain names:
  - identity (not 'user')
  - catalog (not 'product')
  - order (not 'orders')

Bad domain names:
  - user_crud
  - product_table
  - data_model`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if err := runAddDomain(args[0]); err != nil {
			er(err)
		}
	},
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
	domainCmd.AddCommand(addDomainCmd)
	domainCmd.AddCommand(discoverDomainsCmd)
	domainCmd.AddCommand(validateDomainCmd)

	// Flags for add domain
	addDomainCmd.Flags().StringSliceVar(&domainTables, "tables", []string{}, "Database tables for this domain")
	addDomainCmd.Flags().StringVar(&domainDescription, "description", "", "Description of what this domain does")
	addDomainCmd.Flags().BoolVar(&domainValidate, "validate", true, "Validate domain before creation")

	// Flags for discover
	discoverDomainsCmd.Flags().StringSliceVar(&domainTables, "tables", []string{}, "List of database tables to analyze")
	discoverDomainsCmd.MarkFlagRequired("tables")

	// Flags for validate
	validateDomainCmd.Flags().StringSliceVar(&domainTables, "tables", []string{}, "Tables in this domain")
	validateDomainCmd.MarkFlagRequired("tables")
}

// runAddDomain creates a new domain
func runAddDomain(domainName string) error {
	styles := theme.GetCurrentStyles()

	fmt.Println(styles.Title.Render("🏗️  Creating Domain"))
	fmt.Println()

	// Validate if requested
	if domainValidate && len(domainTables) > 0 {
		validationResult := discovery.ValidateDomain(domainName, domainTables)

		// Show warnings
		if len(validationResult.Warnings) > 0 {
			fmt.Println(styles.Warning.Render("⚠️  Validation Warnings:"))
			for _, warning := range validationResult.Warnings {
				fmt.Println(styles.Item.Render(fmt.Sprintf("  %s", warning)))
			}
			fmt.Println()
		}

		// Show suggestions
		if len(validationResult.Suggestions) > 0 {
			fmt.Println(styles.Info.Render("💡 Suggestions:"))
			for _, suggestion := range validationResult.Suggestions {
				fmt.Println(styles.Item.Render(fmt.Sprintf("  %s", suggestion)))
			}
			fmt.Println()
		}

		// Check if valid
		if !validationResult.IsValid {
			return fmt.Errorf("domain validation failed")
		}

		// Ask for confirmation if warnings exist
		if len(validationResult.Warnings) > 0 {
			fmt.Print(styles.Item.Render("Continue anyway? [y/N]: "))
			var response string
			fmt.Scanln(&response)
			if strings.ToLower(strings.TrimSpace(response)) != "y" {
				fmt.Println(styles.Info.Render("Domain creation cancelled"))
				return nil
			}
			fmt.Println()
		}
	}

	// Display configuration
	fmt.Println(styles.Item.Render(fmt.Sprintf("Domain name:  %s", domainName)))
	if domainDescription != "" {
		fmt.Println(styles.Item.Render(fmt.Sprintf("Description:  %s", domainDescription)))
	}
	if len(domainTables) > 0 {
		fmt.Println(styles.Item.Render(fmt.Sprintf("Tables:       %s", strings.Join(domainTables, ", "))))
	}
	fmt.Println()

	// Generate domain
	fmt.Println(styles.Info.Render("✨ Generating domain structure..."))

	if err := generators.GenerateDomain(domainName); err != nil {
		fmt.Println(styles.Error.Render(fmt.Sprintf("❌ Failed to generate domain: %v", err)))
		return err
	}

	fmt.Println(styles.Success.Render("✅ Domain created successfully!"))
	fmt.Println()

	// Show next steps
	fmt.Println(styles.Item.Render("📚 Next steps:"))
	fmt.Println(styles.Item.Render(fmt.Sprintf("  1. Define entities in internal/domain/%s/core/entity/", domainName)))
	fmt.Println(styles.Item.Render(fmt.Sprintf("  2. Create use cases in internal/domain/%s/application/", domainName)))
	fmt.Println(styles.Item.Render("  3. Implement repository adapter in internal/adapter/storage/"))
	fmt.Println(styles.Item.Render("  4. Add HTTP handlers in internal/adapter/http/"))

	return nil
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
