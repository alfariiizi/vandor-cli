package main

import (
	"fmt"

	"github.com/alfariiizi/vandor-cli/internal/discovery"
)

func main() {
	fmt.Println("🧪 Testing Domain Discovery System")
	fmt.Println("===================================")
	fmt.Println()

	// Test 1: E-commerce tables
	testEcommerce()

	// Test 2: Social media tables
	testSocialMedia()

	// Test 3: SaaS platform tables
	testSaaS()

	// Test 4: Single table anti-pattern
	testAntiPatterns()

	// Test 5: Validation
	testValidation()
}

func testEcommerce() {
	fmt.Println("Test 1: E-Commerce Platform")
	fmt.Println("----------------------------")

	tables := []string{
		"users", "profiles", "sessions",
		"products", "categories", "product_images",
		"orders", "order_items", "payments",
		"reviews", "ratings",
		"inventory", "stock_levels",
	}

	opts := discovery.DiscoveryOptions{
		Tables:        tables,
		MinConfidence: 0.5,
		MaxDomains:    10,
		UsePatterns:   true,
		UseHeuristics: true,
	}

	suggestions := discovery.DiscoverDomains(opts)

	fmt.Printf("Input: %d tables\n", len(tables))
	fmt.Printf("Output: %d domain suggestions\n\n", len(suggestions))

	for i, s := range suggestions {
		fmt.Printf("%d. %s (%.0f%% confidence)\n", i+1, s.DisplayName, s.Confidence*100)
		fmt.Printf("   Tables: %v\n", s.Tables)
		fmt.Printf("   Reason: %s\n", s.Reason)
		fmt.Println()
	}

	fmt.Println()
}

func testSocialMedia() {
	fmt.Println("Test 2: Social Media Platform")
	fmt.Println("------------------------------")

	tables := []string{
		"users", "user_profiles", "auth_tokens",
		"posts", "comments", "media",
		"likes", "follows", "shares",
		"messages", "conversations", "notifications",
	}

	opts := discovery.DiscoveryOptions{
		Tables:        tables,
		MinConfidence: 0.5,
		MaxDomains:    10,
		UsePatterns:   true,
		UseHeuristics: true,
	}

	suggestions := discovery.DiscoverDomains(opts)

	fmt.Printf("Input: %d tables\n", len(tables))
	fmt.Printf("Output: %d domain suggestions\n\n", len(suggestions))

	for i, s := range suggestions {
		fmt.Printf("%d. %s (%.0f%% confidence)\n", i+1, s.DisplayName, s.Confidence*100)
		fmt.Printf("   Tables: %v\n", s.Tables)
		fmt.Printf("   Pattern: %s\n", s.Pattern)
		fmt.Println()
	}

	fmt.Println()
}

func testSaaS() {
	fmt.Println("Test 3: SaaS Platform")
	fmt.Println("---------------------")

	tables := []string{
		"users", "organizations", "memberships",
		"projects", "tasks", "task_comments",
		"subscriptions", "invoices", "payment_methods",
		"api_keys", "webhooks", "audit_logs",
	}

	opts := discovery.DiscoveryOptions{
		Tables:        tables,
		MinConfidence: 0.5,
		MaxDomains:    10,
		UsePatterns:   true,
		UseHeuristics: true,
	}

	suggestions := discovery.DiscoverDomains(opts)

	fmt.Printf("Input: %d tables\n", len(tables))
	fmt.Printf("Output: %d domain suggestions\n\n", len(suggestions))

	for i, s := range suggestions {
		fmt.Printf("%d. %s (%.0f%% confidence)\n", i+1, s.DisplayName, s.Confidence*100)
		fmt.Printf("   Tables: %v\n", s.Tables)
		fmt.Println()
	}

	fmt.Println()
}

func testAntiPatterns() {
	fmt.Println("Test 4: Anti-Patterns Detection")
	fmt.Println("--------------------------------")

	// Test single table domain
	fmt.Println("Case 1: Single table domain")
	result := discovery.ValidateDomain("user", []string{"users"})
	fmt.Printf("Valid: %v\n", result.IsValid)
	fmt.Printf("Warnings: %d\n", len(result.Warnings))
	for _, w := range result.Warnings {
		fmt.Printf("  - %s\n", w)
	}
	for _, s := range result.Suggestions {
		fmt.Printf("  💡 %s\n", s)
	}
	fmt.Println()

	// Test table-named domain
	fmt.Println("Case 2: Table-named domain")
	result2 := discovery.ValidateDomain("products", []string{"products"})
	fmt.Printf("Valid: %v\n", result2.IsValid)
	fmt.Printf("Warnings: %d\n", len(result2.Warnings))
	for _, w := range result2.Warnings {
		fmt.Printf("  - %s\n", w)
	}
	fmt.Println()

	// Test good domain
	fmt.Println("Case 3: Good domain design")
	result3 := discovery.ValidateDomain("identity", []string{"users", "sessions", "profiles", "auth_tokens"})
	fmt.Printf("Valid: %v\n", result3.IsValid)
	fmt.Printf("Warnings: %d\n", len(result3.Warnings))
	if len(result3.Warnings) == 0 {
		fmt.Println("  ✅ No warnings - good domain design!")
	}
	fmt.Println()
}

func testValidation() {
	fmt.Println("Test 5: Domain Validation & Suggestions")
	fmt.Println("----------------------------------------")

	testCases := []struct {
		name   string
		domain string
		tables []string
	}{
		{
			name:   "Single table",
			domain: "post",
			tables: []string{"posts"},
		},
		{
			name:   "Well-designed domain",
			domain: "catalog",
			tables: []string{"products", "categories", "product_images", "brands"},
		},
		{
			name:   "CRUD-named domain",
			domain: "user_crud",
			tables: []string{"users", "profiles"},
		},
	}

	for _, tc := range testCases {
		fmt.Printf("Case: %s\n", tc.Name)
		fmt.Printf("Domain: %s, Tables: %v\n", tc.domain, tc.tables)

		result := discovery.ValidateDomain(tc.domain, tc.tables)
		improvements := discovery.SuggestImprovements(tc.domain, tc.tables)

		if result.IsValid && len(result.Warnings) == 0 {
			fmt.Println("  ✅ Valid domain")
		} else {
			fmt.Println("  ⚠️  Has warnings")
			for _, w := range result.Warnings {
				fmt.Printf("     %s\n", w)
			}
		}

		if len(improvements) > 0 {
			fmt.Println("  💡 Improvements:")
			for _, imp := range improvements {
				fmt.Printf("     %s\n", imp)
			}
		}

		fmt.Println()
	}
}
