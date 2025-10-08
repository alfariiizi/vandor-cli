package main

import (
	"testing"

	"github.com/alfariiizi/vandor-cli/internal/discovery"
)

// TestPatternDiscovery tests pattern-based domain discovery
func TestPatternDiscovery(t *testing.T) {
	tables := []string{"users", "sessions", "profiles", "products", "orders"}

	opts := discovery.DiscoveryOptions{
		Tables:        tables,
		MinConfidence: 0.5,
		MaxDomains:    10,
		UsePatterns:   true,
		UseHeuristics: false,
	}

	suggestions := discovery.DiscoverDomains(opts)

	if len(suggestions) == 0 {
		t.Error("Expected at least one suggestion, got none")
	}

	// Check confidence range
	for _, s := range suggestions {
		if s.Confidence < 0.0 || s.Confidence > 1.0 {
			t.Errorf("Confidence %f out of range [0.0, 1.0]", s.Confidence)
		}
	}
}

// TestPrefixGrouping tests prefix-based grouping
func TestPrefixGrouping(t *testing.T) {
	tables := []string{"user_accounts", "user_profiles", "order_headers", "order_items"}

	opts := discovery.DiscoveryOptions{
		Tables:        tables,
		MinConfidence: 0.5,
		MaxDomains:    10,
		UsePatterns:   false,
		UseHeuristics: true,
	}

	suggestions := discovery.DiscoverDomains(opts)

	if len(suggestions) < 2 {
		t.Errorf("Expected at least 2 prefix groups, got %d", len(suggestions))
	}
}

// TestSingleTableAntiPattern tests single table anti-pattern detection
func TestSingleTableAntiPattern(t *testing.T) {
	result := discovery.ValidateDomain("user", []string{"users"})

	if len(result.Warnings) < 2 {
		t.Errorf("Expected at least 2 warnings for single table domain, got %d", len(result.Warnings))
	}
}

// TestGoodDomainDesign tests that good domains pass validation
func TestGoodDomainDesign(t *testing.T) {
	result := discovery.ValidateDomain("identity", []string{"users", "sessions", "profiles", "auth_tokens"})

	if !result.IsValid {
		t.Error("Expected good domain to be valid")
	}

	if len(result.Warnings) > 0 {
		t.Errorf("Expected no warnings for good domain, got %d", len(result.Warnings))
	}
}

// TestCRUDNamingAntiPattern tests CRUD naming anti-pattern detection
func TestCRUDNamingAntiPattern(t *testing.T) {
	result := discovery.ValidateDomain("user_crud", []string{"users", "profiles"})

	hasWarning := false
	for _, w := range result.Warnings {
		if containsSubstr(w, "CRUD") || containsSubstr(w, "data-centric") {
			hasWarning = true
			break
		}
	}

	if !hasWarning {
		t.Error("Expected CRUD naming warning")
	}
}

// TestConfidenceScoring tests confidence score calculations
func TestConfidenceScoring(t *testing.T) {
	tables := []string{"users", "sessions", "profiles", "auth_tokens", "passwords"}

	opts := discovery.DiscoveryOptions{
		Tables:        tables,
		MinConfidence: 0.5,
		MaxDomains:    5,
		UsePatterns:   true,
		UseHeuristics: false,
	}

	suggestions := discovery.DiscoverDomains(opts)

	if len(suggestions) == 0 {
		t.Fatal("Expected suggestions")
	}

	// Check sorted by confidence (descending)
	for i := 1; i < len(suggestions); i++ {
		if suggestions[i].Confidence > suggestions[i-1].Confidence {
			t.Error("Results not sorted by confidence descending")
		}
	}

	// Check confidence in valid range
	for _, s := range suggestions {
		if s.Confidence < 0.5 || s.Confidence > 1.0 {
			t.Errorf("Confidence %f outside expected range [0.5, 1.0]", s.Confidence)
		}
	}
}

// TestPatternMatching tests pattern matching functionality
func TestPatternMatching(t *testing.T) {
	patterns := discovery.MatchTableToPatterns("users")

	if len(patterns) == 0 {
		t.Error("Expected 'users' to match at least one pattern")
	}

	if patterns[0].Name != "identity" {
		t.Errorf("Expected first match to be 'identity', got '%s'", patterns[0].Name)
	}
}

// TestImprovementSuggestions tests improvement suggestion generation
func TestImprovementSuggestions(t *testing.T) {
	improvements := discovery.SuggestImprovements("post", []string{"posts"})

	if len(improvements) == 0 {
		t.Error("Expected improvement suggestions for single table domain")
	}
}

// TestMultiStrategyMerging tests that multiple strategies can work together
func TestMultiStrategyMerging(t *testing.T) {
	tables := []string{"users", "sessions", "user_profiles"}

	opts := discovery.DiscoveryOptions{
		Tables:        tables,
		MinConfidence: 0.5,
		MaxDomains:    10,
		UsePatterns:   true,  // Will match "users", "sessions" to identity
		UseHeuristics: true,  // Will group "user_*" tables
	}

	suggestions := discovery.DiscoverDomains(opts)

	if len(suggestions) == 0 {
		t.Fatal("Expected suggestions from multiple strategies")
	}

	// When strategies agree, confidence should be higher
	for _, s := range suggestions {
		if len(s.Tables) > 1 && s.Confidence < 0.7 {
			t.Errorf("Expected higher confidence for multi-table domain, got %f", s.Confidence)
		}
	}
}

// TestOversizedDomain tests oversized domain detection
func TestOversizedDomain(t *testing.T) {
	// Create a domain with 12 tables (> 10)
	tables := make([]string, 12)
	for i := 0; i < 12; i++ {
		tables[i] = "table_" + string(rune('a'+i))
	}

	result := discovery.ValidateDomain("huge", tables)

	hasWarning := false
	for _, w := range result.Warnings {
		if containsSubstr(w, "too many tables") || containsSubstr(w, "oversized") {
			hasWarning = true
			break
		}
	}

	if !hasWarning {
		t.Error("Expected oversized domain warning for 12 tables")
	}
}

// TestInvalidDomainName tests invalid domain name detection
func TestInvalidDomainName(t *testing.T) {
	// Test various invalid names
	invalidNames := []string{
		"User-Domain",  // Contains hyphen
		"123domain",    // Starts with number
		"domain space", // Contains space
		"UPPERCASE",    // All uppercase
	}

	for _, name := range invalidNames {
		result := discovery.ValidateDomain(name, []string{"table1", "table2"})

		if result.IsValid {
			t.Errorf("Expected domain name '%s' to be invalid", name)
		}
	}

	// Test valid name
	result := discovery.ValidateDomain("valid_domain", []string{"table1", "table2"})
	if !result.IsValid {
		t.Error("Expected 'valid_domain' to be valid")
	}
}

// TestEcommerceScenario tests a realistic e-commerce scenario
func TestEcommerceScenario(t *testing.T) {
	tables := []string{
		"users", "profiles", "sessions",
		"products", "categories", "product_images",
		"orders", "order_items", "payments",
		"reviews", "ratings",
	}

	opts := discovery.DiscoveryOptions{
		Tables:        tables,
		MinConfidence: 0.5,
		MaxDomains:    10,
		UsePatterns:   true,
		UseHeuristics: true,
	}

	suggestions := discovery.DiscoverDomains(opts)

	if len(suggestions) < 3 {
		t.Errorf("Expected at least 3 domain suggestions for e-commerce, got %d", len(suggestions))
	}

	// Check for expected domains
	expectedDomains := []string{"identity", "catalog", "order"}
	for _, expected := range expectedDomains {
		found := false
		for _, s := range suggestions {
			if s.Name == expected || containsSubstr(s.Name, expected) {
				found = true
				break
			}
		}
		if !found {
			t.Logf("Warning: Expected domain '%s' not found in suggestions", expected)
		}
	}
}

// Helper function
func containsSubstr(s, substr string) bool {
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
