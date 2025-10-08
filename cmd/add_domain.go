package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/alfariiizi/vandor-cli/internal/command"
	"github.com/alfariiizi/vandor-cli/internal/tui"
)

var addDomainCmd = &cobra.Command{
	Use:   "domain [name]",
	Short: "Create a new domain (business capability)",
	Long: `Create a new domain representing a business capability in your hexagonal architecture.

A domain represents a distinct business capability, NOT a database table. Use Event Storming
or business capability analysis to identify proper domain boundaries.

Examples:
  • Identity domain: users, sessions, profiles, auth tokens
  • Order domain: orders, order_items, payments, shipments
  • Catalog domain: products, categories, inventory

The generated structure follows hexagonal architecture with:
  - core/entity/     Domain entities and business rules
  - core/value/      Value objects
  - core/aggregate/  Aggregate roots
  - port/           Interfaces (repository, service ports)
  - application/    Use cases and business workflows

If no name is provided, an interactive TUI will guide you through domain creation.`,
	Example: `  # Create a domain for user management
  vandor add domain identity

  # Create an order management domain
  vandor add domain order

  # Interactive mode (opens TUI)
  vandor add domain`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// If no arguments provided, launch TUI for this specific command
		if len(args) == 0 {
			if err := tui.LaunchDirectCommand("add", "domain"); err != nil {
				er(fmt.Sprintf("Failed to launch TUI: %v", err))
			}
			return
		}

		// Use unified command system for direct execution
		registry := command.GetGlobalRegistry()
		unifiedCmd, exists := registry.Get("add", "domain")
		if !exists {
			er("Domain command not found in registry")
		}

		// Create command context
		ctx := command.NewCommandContext(args)

		// Execute the unified command
		if err := unifiedCmd.Execute(ctx); err != nil {
			er(fmt.Sprintf("Failed to execute domain command: %v", err))
		}
	},
}

func init() {
	addCmd.AddCommand(addDomainCmd)
}
