package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/alfariiizi/vandor-cli/internal/generators"
)

var (
	testTypes       []string
	testComponent   string
	testDomain      string
	unitTest        bool
	integrationTest bool
	bddTest         bool
)

var addTestCmd = &cobra.Command{
	Use:   "test [component]",
	Short: "Generate test files for a component",
	Long: `Generate test files (unit, integration, or BDD) for a domain component.

Examples:
  # Generate unit test for an entity
  vandor add test entity --domain=order --component=Order

  # Generate integration test for a use case
  vandor add test usecase --domain=order --component=CreateOrder --integration

  # Generate all types of tests
  vandor add test usecase --domain=order --component=CreateOrder --unit --integration --bdd

  # Short form (infer from path)
  vandor add test order/CreateOrder --unit`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if err := runAddTest(args); err != nil {
			er(err)
		}
	},
}

func init() {
	addCmd.AddCommand(addTestCmd)

	addTestCmd.Flags().StringVar(&testDomain, "domain", "", "Domain name (e.g., order)")
	addTestCmd.Flags().StringVar(&testComponent, "component", "", "Component name (e.g., CreateOrder)")
	addTestCmd.Flags().BoolVar(&unitTest, "unit", false, "Generate unit test")
	addTestCmd.Flags().BoolVar(&integrationTest, "integration", false, "Generate integration test")
	addTestCmd.Flags().BoolVar(&bddTest, "bdd", false, "Generate BDD spec test")
}

func runAddTest(args []string) error {
	var componentType string
	var domain string
	var component string

	// Parse arguments
	if len(args) > 0 {
		// Try to parse as path (e.g., "order/CreateOrder" or "entity")
		parts := strings.Split(args[0], "/")
		if len(parts) == 2 {
			// Format: domain/Component
			domain = parts[0]
			component = parts[1]
			// Infer type based on naming convention
			componentType = inferComponentType(component)
		} else if len(parts) == 1 {
			// Just component type
			componentType = parts[0]
		}
	}

	// Override with flags if provided
	if testDomain != "" {
		domain = testDomain
	}
	if testComponent != "" {
		component = testComponent
	}

	// Validate inputs
	if domain == "" {
		return fmt.Errorf("domain is required (use --domain flag or path format)")
	}
	if component == "" {
		return fmt.Errorf("component name is required (use --component flag or path format)")
	}
	if componentType == "" {
		return fmt.Errorf("component type is required (use argument or it will be inferred)")
	}

	// Determine test types to generate
	var testTypesToGenerate []generators.TestType

	// If no flags specified, default to unit test
	if !unitTest && !integrationTest && !bddTest {
		unitTest = true
	}

	if unitTest {
		testTypesToGenerate = append(testTypesToGenerate, generators.TestTypeUnit)
	}
	if integrationTest {
		testTypesToGenerate = append(testTypesToGenerate, generators.TestTypeIntegration)
	}
	if bddTest {
		testTypesToGenerate = append(testTypesToGenerate, generators.TestTypeBDD)
	}

	// Generate tests
	opts := generators.TestGeneratorOptions{
		DomainName:    domain,
		ComponentName: component,
		ComponentType: componentType,
		TestTypes:     testTypesToGenerate,
	}

	if err := generators.GenerateTest(opts); err != nil {
		return fmt.Errorf("failed to generate tests: %w", err)
	}

	// Success message
	fmt.Println("\n✅ Test generation complete!")
	fmt.Printf("\nGenerated tests for: %s/%s (%s)\n", domain, component, componentType)
	fmt.Println("\nNext steps:")
	fmt.Println("  1. Implement the test logic (look for TODO comments)")
	fmt.Println("  2. Run tests: go test ./...")
	fmt.Println("  3. Check coverage: go test -cover ./...")

	return nil
}

// inferComponentType tries to infer the component type from the name
func inferComponentType(name string) string {
	// Common patterns:
	// - "CreateOrder", "GetUser" -> usecase
	// - "Order", "User" -> entity
	// - "OrderService" -> service

	if strings.HasSuffix(name, "Service") {
		return "service"
	}

	// Check if it starts with a verb (likely a use case)
	verbs := []string{"Create", "Get", "Update", "Delete", "List", "Find", "Search", "Validate", "Process"}
	for _, verb := range verbs {
		if strings.HasPrefix(name, verb) {
			return "usecase"
		}
	}

	// Default to entity
	return "entity"
}
