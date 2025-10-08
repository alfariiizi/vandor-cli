package discovery

import (
	"fmt"
	"strings"
)

// ValidateDomain checks if a domain definition is following best practices
func ValidateDomain(domainName string, tables []string) ValidationResult {
	result := ValidationResult{
		IsValid:     true,
		Warnings:    []string{},
		Suggestions: []string{},
	}

	// Check 1: Single table domain (anti-pattern)
	if len(tables) == 1 {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("⚠️  Single table domain detected: '%s'", domainName))
		result.Suggestions = append(result.Suggestions,
			"Consider if this is really a business capability or just CRUD operations.")
		result.Suggestions = append(result.Suggestions,
			"Suggestion: Group with related tables (e.g., user + session + profile → identity)")
	}

	// Check 2: Table-named domain (anti-pattern)
	if len(tables) == 1 && isTableNameDomain(domainName, tables[0]) {
		result.Warnings = append(result.Warnings,
			"⚠️  Domain name matches table name - this suggests table-based design")
		result.Suggestions = append(result.Suggestions,
			"Use business capability names instead (e.g., 'identity' not 'user')")
	}

	// Check 3: Too many tables (might be too broad)
	if len(tables) > 10 {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("⚠️  Large domain with %d tables - might be too broad", len(tables)))
		result.Suggestions = append(result.Suggestions,
			"Consider splitting into smaller, focused domains for better maintainability")
	}

	// Check 4: CRUD-like domain names (anti-pattern)
	crudPatterns := []string{"crud", "data", "table", "model", "entity"}
	for _, pattern := range crudPatterns {
		if contains(toLower(domainName), pattern) {
			result.Warnings = append(result.Warnings,
				fmt.Sprintf("⚠️  Domain name '%s' suggests data-centric (not business-centric) design", domainName))
			result.Suggestions = append(result.Suggestions,
				"Use business capability names (e.g., 'catalog', 'order', 'billing')")
			break
		}
	}

	// Check 5: Recommend known patterns
	if len(tables) > 0 {
		matchedPatterns := MatchTableToPatterns(tables[0])
		if len(matchedPatterns) > 0 && domainName != matchedPatterns[0].Name {
			result.Suggestions = append(result.Suggestions,
				fmt.Sprintf("💡 Tables match the '%s' pattern - consider using that domain name", matchedPatterns[0].DisplayName))
		}
	}

	// Check 6: Validate domain name format
	if !isValidDomainName(domainName) {
		result.IsValid = false
		result.Warnings = append(result.Warnings,
			"❌ Invalid domain name format")
		result.Suggestions = append(result.Suggestions,
			"Domain names should be lowercase, alphanumeric, with underscores allowed (e.g., 'user_management')")
	}

	return result
}

// SuggestImprovements analyzes a domain and suggests improvements
func SuggestImprovements(domainName string, tables []string) []string {
	suggestions := []string{}

	// If single table, suggest related tables from patterns
	if len(tables) == 1 {
		matchedPatterns := MatchTableToPatterns(tables[0])
		if len(matchedPatterns) > 0 {
			pattern := matchedPatterns[0]
			relatedTables := []string{}
			for _, tableName := range pattern.TableNames {
				if tableName != tables[0] {
					relatedTables = append(relatedTables, tableName)
					if len(relatedTables) >= 3 {
						break
					}
				}
			}

			if len(relatedTables) > 0 {
				suggestions = append(suggestions,
					fmt.Sprintf("💡 Consider adding related tables: %s", strings.Join(relatedTables, ", ")))
			}
		}
	}

	// Suggest better domain name based on patterns
	if len(tables) > 0 {
		discoveryOpts := DiscoveryOptions{
			Tables:        tables,
			MinConfidence: 0.5,
			MaxDomains:    1,
			UsePatterns:   true,
			UseHeuristics: false,
		}

		discovered := DiscoverDomains(discoveryOpts)
		if len(discovered) > 0 && discovered[0].Name != domainName {
			suggestions = append(suggestions,
				fmt.Sprintf("💡 Suggested domain name: '%s' (confidence: %.0f%%)",
					discovered[0].Name, discovered[0].Confidence*100))
		}
	}

	return suggestions
}

// Helper functions

func isTableNameDomain(domainName, tableName string) bool {
	// Check if domain name is just singular/plural version of table
	domainLower := toLower(domainName)
	tableLower := toLower(tableName)

	// Exact match
	if domainLower == tableLower {
		return true
	}

	// Singular/plural match
	if domainLower+"s" == tableLower || domainLower == tableLower+"s" {
		return true
	}

	// Remove common suffixes
	domainStripped := strings.TrimSuffix(domainLower, "s")
	tableStripped := strings.TrimSuffix(tableLower, "s")
	if domainStripped == tableStripped {
		return true
	}

	return false
}

func isValidDomainName(name string) bool {
	if len(name) == 0 {
		return false
	}

	// Must start with letter
	first := name[0]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z')) {
		return false
	}

	// Can only contain alphanumeric and underscores
	for _, r := range name {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_') {
			return false
		}
	}

	return true
}
