package main

import (
	"fmt"
	"os"

	"github.com/alfariiizi/vandor-cli/internal/discovery"
)

func main() {
	fmt.Println("🧪 Priority 5: Live Functional Test")
	fmt.Println("====================================")
	fmt.Println()

	// Track test results
	passed := 0
	failed := 0

	// Test 1: Pattern-based Discovery
	fmt.Println("Test 1: Pattern-based Discovery (E-commerce)")
	fmt.Println("----------------------------------------------")

	tables1 := []string{
		"users", "profiles", "sessions",
		"products", "categories", "product_images",
		"orders", "order_items", "payments",
		"reviews", "ratings",
	}

	opts1 := discovery.DiscoveryOptions{
		Tables:        tables1,
		MinConfidence: 0.5,
		MaxDomains:    10,
		UsePatterns:   true,
		UseHeuristics: true,
	}

	suggestions1 := discovery.DiscoverDomains(opts1)

	fmt.Printf("Input: %d tables\n", len(tables1))
	fmt.Printf("Output: %d domain suggestions\n", len(suggestions1))

	if len(suggestions1) > 0 {
		fmt.Println("✓ PASSED - Discovered domains")
		passed++

		for i, s := range suggestions1 {
			fmt.Printf("\n  %d. %s (%.0f%% confidence)\n", i+1, s.DisplayName, s.Confidence*100)
			fmt.Printf("     Tables: %v\n", s.Tables)
			fmt.Printf("     Reason: %s\n", s.Reason)
		}
	} else {
		fmt.Println("✗ FAILED - No suggestions found")
		failed++
	}

	fmt.Println()

	// Test 2: Prefix-based Discovery
	fmt.Println("Test 2: Prefix-based Discovery")
	fmt.Println("--------------------------------")

	tables2 := []string{
		"user_accounts", "user_profiles", "user_sessions",
		"order_headers", "order_items", "order_payments",
		"product_catalog", "product_categories",
	}

	opts2 := discovery.DiscoveryOptions{
		Tables:        tables2,
		MinConfidence: 0.5,
		MaxDomains:    10,
		UsePatterns:   false, // Only prefix-based
		UseHeuristics: true,
	}

	suggestions2 := discovery.DiscoverDomains(opts2)

	fmt.Printf("Input: %d tables with prefixes\n", len(tables2))
	fmt.Printf("Output: %d domain suggestions\n", len(suggestions2))

	if len(suggestions2) >= 3 {
		fmt.Println("✓ PASSED - Grouped by prefix")
		passed++

		for i, s := range suggestions2 {
			fmt.Printf("\n  %d. %s\n", i+1, s.Name)
			fmt.Printf("     Tables: %v\n", s.Tables)
		}
	} else {
		fmt.Printf("✗ FAILED - Expected at least 3 groups, got %d\n", len(suggestions2))
		failed++
	}

	fmt.Println()

	// Test 3: Single Table Anti-pattern
	fmt.Println("Test 3: Single Table Anti-pattern Detection")
	fmt.Println("--------------------------------------------")

	result3 := discovery.ValidateDomain("user", []string{"users"})

	fmt.Printf("Domain: 'user' with table 'users'\n")
	fmt.Printf("Warnings: %d\n", len(result3.Warnings))

	if len(result3.Warnings) >= 2 {
		fmt.Println("✓ PASSED - Detected anti-patterns")
		passed++

		for _, w := range result3.Warnings {
			fmt.Printf("  %s\n", w)
		}
	} else {
		fmt.Println("✗ FAILED - Should detect single table + table-named anti-patterns")
		failed++
	}

	fmt.Println()

	// Test 4: Good Domain Design
	fmt.Println("Test 4: Good Domain Design Validation")
	fmt.Println("--------------------------------------")

	result4 := discovery.ValidateDomain("identity", []string{"users", "sessions", "profiles", "auth_tokens"})

	fmt.Printf("Domain: 'identity' with 4 tables\n")
	fmt.Printf("Valid: %v\n", result4.IsValid)
	fmt.Printf("Warnings: %d\n", len(result4.Warnings))

	if result4.IsValid && len(result4.Warnings) == 0 {
		fmt.Println("✓ PASSED - Good domain design accepted")
		passed++
	} else {
		fmt.Println("✗ FAILED - Good domain should have no warnings")
		failed++
		for _, w := range result4.Warnings {
			fmt.Printf("  %s\n", w)
		}
	}

	fmt.Println()

	// Test 5: CRUD Naming Anti-pattern
	fmt.Println("Test 5: CRUD Naming Anti-pattern Detection")
	fmt.Println("-------------------------------------------")

	result5 := discovery.ValidateDomain("user_crud", []string{"users", "profiles"})

	fmt.Printf("Domain: 'user_crud'\n")
	fmt.Printf("Warnings: %d\n", len(result5.Warnings))

	hasCRUDWarning := false
	for _, w := range result5.Warnings {
		if contains(w, "CRUD") || contains(w, "data-centric") {
			hasCRUDWarning = true
			break
		}
	}

	if hasCRUDWarning {
		fmt.Println("✓ PASSED - Detected CRUD naming anti-pattern")
		passed++

		for _, w := range result5.Warnings {
			fmt.Printf("  %s\n", w)
		}
	} else {
		fmt.Println("✗ FAILED - Should detect CRUD naming")
		failed++
	}

	fmt.Println()

	// Test 6: Improvement Suggestions
	fmt.Println("Test 6: Improvement Suggestions")
	fmt.Println("--------------------------------")

	improvements := discovery.SuggestImprovements("post", []string{"posts"})

	fmt.Printf("Domain: 'post' with single table 'posts'\n")
	fmt.Printf("Suggestions: %d\n", len(improvements))

	if len(improvements) > 0 {
		fmt.Println("✓ PASSED - Generated improvement suggestions")
		passed++

		for _, imp := range improvements {
			fmt.Printf("  %s\n", imp)
		}
	} else {
		fmt.Println("✗ FAILED - Should suggest improvements")
		failed++
	}

	fmt.Println()

	// Test 7: Confidence Scoring
	fmt.Println("Test 7: Confidence Scoring")
	fmt.Println("---------------------------")

	tables7 := []string{"users", "sessions", "profiles", "auth_tokens", "passwords"}

	opts7 := discovery.DiscoveryOptions{
		Tables:        tables7,
		MinConfidence: 0.5,
		MaxDomains:    5,
		UsePatterns:   true,
		UseHeuristics: false,
	}

	suggestions7 := discovery.DiscoverDomains(opts7)

	if len(suggestions7) > 0 {
		highestConf := suggestions7[0].Confidence
		fmt.Printf("Highest confidence: %.2f\n", highestConf)

		if highestConf >= 0.5 && highestConf <= 1.0 {
			fmt.Println("✓ PASSED - Confidence in valid range")
			passed++
		} else {
			fmt.Printf("✗ FAILED - Confidence %.2f out of range\n", highestConf)
			failed++
		}

		// Check sorted by confidence
		sorted := true
		for i := 1; i < len(suggestions7); i++ {
			if suggestions7[i].Confidence > suggestions7[i-1].Confidence {
				sorted = false
				break
			}
		}

		if sorted {
			fmt.Println("✓ Results sorted by confidence (descending)")
		} else {
			fmt.Println("✗ Results not properly sorted")
		}
	} else {
		fmt.Println("✗ FAILED - No suggestions")
		failed++
	}

	fmt.Println()

	// Test 8: Pattern Matching
	fmt.Println("Test 8: Pattern Matching")
	fmt.Println("-------------------------")

	// Test identity pattern
	patterns := discovery.MatchTableToPatterns("users")

	fmt.Printf("Table 'users' matches %d patterns\n", len(patterns))

	if len(patterns) > 0 {
		fmt.Printf("First match: %s\n", patterns[0].DisplayName)

		if patterns[0].Name == "identity" {
			fmt.Println("✓ PASSED - Correctly matched to Identity pattern")
			passed++
		} else {
			fmt.Printf("✗ FAILED - Expected 'identity', got '%s'\n", patterns[0].Name)
			failed++
		}
	} else {
		fmt.Println("✗ FAILED - Should match at least one pattern")
		failed++
	}

	fmt.Println()

	// Final Summary
	fmt.Println(repeat("=", 60))
	fmt.Println("Test Summary")
	fmt.Println(repeat("=", 60))
	fmt.Printf("Total: %d tests\n", passed+failed)
	fmt.Printf("Passed: %d ✓\n", passed)
	fmt.Printf("Failed: %d ✗\n", failed)
	fmt.Println()

	if failed == 0 {
		fmt.Println("🎉 All tests PASSED!")
		fmt.Println()
		fmt.Println("Priority 5 is fully functional:")
		fmt.Println("  ✓ Pattern-based discovery works")
		fmt.Println("  ✓ Prefix-based grouping works")
		fmt.Println("  ✓ Anti-pattern detection works")
		fmt.Println("  ✓ Domain validation works")
		fmt.Println("  ✓ Improvement suggestions work")
		fmt.Println("  ✓ Confidence scoring works")
		fmt.Println("  ✓ Pattern matching works")
		fmt.Println()
		fmt.Println("Status: ✅ PRODUCTION READY")
		os.Exit(0)
	} else {
		fmt.Println("⚠️  Some tests failed!")
		fmt.Println("Review the failures above.")
		os.Exit(1)
	}
}

// Helper functions
func contains(s, substr string) bool {
	n := len(substr)
	if n == 0 {
		return true
	}
	if n > len(s) {
		return false
	}
	for i := 0; i <= len(s)-n; i++ {
		if s[i:i+n] == substr {
			return true
		}
	}
	return false
}

func repeat(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}
