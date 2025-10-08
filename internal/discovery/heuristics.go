package discovery

import (
	"fmt"
	"sort"
	"strings"
)

// DiscoverDomains analyzes tables and suggests domain groupings
func DiscoverDomains(opts DiscoveryOptions) []DomainSuggestion {
	suggestions := []DomainSuggestion{}

	// Set defaults
	if opts.MinConfidence == 0 {
		opts.MinConfidence = 0.5
	}
	if opts.MaxDomains == 0 {
		opts.MaxDomains = 10
	}
	if !opts.UsePatterns && !opts.UseHeuristics {
		opts.UsePatterns = true
		opts.UseHeuristics = true
	}

	// Strategy 1: Pattern-based discovery
	if opts.UsePatterns {
		patternSuggestions := discoverByPatterns(opts.Tables)
		suggestions = append(suggestions, patternSuggestions...)
	}

	// Strategy 2: Prefix-based grouping
	if opts.UseHeuristics {
		prefixSuggestions := discoverByPrefix(opts.Tables)
		suggestions = append(suggestions, prefixSuggestions...)
	}

	// Strategy 3: Relationship-based clustering (if relationships provided)
	if opts.UseHeuristics && len(opts.Relationships) > 0 {
		relationshipSuggestions := discoverByRelationships(opts.Tables, opts.Relationships)
		suggestions = append(suggestions, relationshipSuggestions...)
	}

	// Merge similar suggestions
	merged := mergeSuggestions(suggestions)

	// Filter by confidence
	filtered := []DomainSuggestion{}
	for _, s := range merged {
		if s.Confidence >= opts.MinConfidence {
			filtered = append(filtered, s)
		}
	}

	// Sort by confidence (descending)
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Confidence > filtered[j].Confidence
	})

	// Limit to max domains
	if len(filtered) > opts.MaxDomains {
		filtered = filtered[:opts.MaxDomains]
	}

	return filtered
}

// discoverByPatterns uses known business patterns to suggest domains
func discoverByPatterns(tables []string) []DomainSuggestion {
	suggestions := []DomainSuggestion{}
	patterns := GetKnownPatterns()

	// Map pattern to tables
	patternMatches := make(map[string][]string)
	tableMatched := make(map[string]bool)

	for _, table := range tables {
		matches := MatchTableToPatterns(table)
		for _, pattern := range matches {
			patternMatches[pattern.Name] = append(patternMatches[pattern.Name], table)
			tableMatched[table] = true
		}
	}

	// Create suggestions from pattern matches
	for _, pattern := range patterns {
		matchedTables, ok := patternMatches[pattern.Name]
		if !ok || len(matchedTables) == 0 {
			continue
		}

		// Calculate confidence based on number of matched tables
		confidence := calculatePatternConfidence(matchedTables, pattern)

		suggestions = append(suggestions, DomainSuggestion{
			Name:        pattern.Name,
			DisplayName: pattern.DisplayName,
			Description: pattern.Description,
			Tables:      matchedTables,
			Confidence:  confidence,
			Reason:      fmt.Sprintf("Matched %d tables to %s pattern", len(matchedTables), pattern.DisplayName),
			Pattern:     "known_pattern",
		})
	}

	// Handle unmatched tables - suggest generic domain
	unmatchedTables := []string{}
	for _, table := range tables {
		if !tableMatched[table] {
			unmatchedTables = append(unmatchedTables, table)
		}
	}

	if len(unmatchedTables) > 0 {
		suggestions = append(suggestions, DomainSuggestion{
			Name:        "core",
			DisplayName: "Core Business Logic",
			Description: "Tables not matching known patterns",
			Tables:      unmatchedTables,
			Confidence:  0.3,
			Reason:      fmt.Sprintf("%d tables with no clear pattern match", len(unmatchedTables)),
			Pattern:     "unmatched",
		})
	}

	return suggestions
}

// discoverByPrefix groups tables by common prefixes
func discoverByPrefix(tables []string) []DomainSuggestion {
	suggestions := []DomainSuggestion{}

	// Group tables by prefix (before first underscore)
	prefixGroups := make(map[string][]string)

	for _, table := range tables {
		prefix := extractPrefix(table)
		if prefix != "" {
			prefixGroups[prefix] = append(prefixGroups[prefix], table)
		}
	}

	// Create suggestions from prefix groups (only if > 1 table with same prefix)
	for prefix, groupTables := range prefixGroups {
		if len(groupTables) <= 1 {
			continue // Skip single-table groups
		}

		confidence := 0.6 // Medium confidence for prefix matching
		if len(groupTables) >= 3 {
			confidence = 0.75 // Higher confidence for larger groups
		}

		suggestions = append(suggestions, DomainSuggestion{
			Name:        prefix,
			DisplayName: capitalize(prefix),
			Description: fmt.Sprintf("Tables with '%s_' prefix", prefix),
			Tables:      groupTables,
			Confidence:  confidence,
			Reason:      fmt.Sprintf("%d tables share the '%s_' prefix", len(groupTables), prefix),
			Pattern:     "prefix_grouping",
		})
	}

	return suggestions
}

// discoverByRelationships analyzes foreign key relationships to find clusters
func discoverByRelationships(tables []string, relationships []TableRelationship) []DomainSuggestion {
	suggestions := []DomainSuggestion{}

	// Build adjacency map
	adjacency := make(map[string][]string)
	for _, rel := range relationships {
		adjacency[rel.FromTable] = append(adjacency[rel.FromTable], rel.ToTable)
		adjacency[rel.ToTable] = append(adjacency[rel.ToTable], rel.FromTable)
	}

	// Find strongly connected components (simple clustering)
	visited := make(map[string]bool)
	clusters := [][]string{}

	for _, table := range tables {
		if visited[table] {
			continue
		}

		cluster := []string{}
		queue := []string{table}

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			if visited[current] {
				continue
			}

			visited[current] = true
			cluster = append(cluster, current)

			// Add related tables to queue
			for _, related := range adjacency[current] {
				if !visited[related] {
					queue = append(queue, related)
				}
			}
		}

		if len(cluster) > 1 {
			clusters = append(clusters, cluster)
		}
	}

	// Create suggestions from clusters
	for i, cluster := range clusters {
		// Try to infer domain name from cluster
		domainName := inferDomainNameFromCluster(cluster)

		confidence := 0.7 // Good confidence for relationship-based clustering
		if len(cluster) >= 4 {
			confidence = 0.8 // Higher for larger clusters
		}

		suggestions = append(suggestions, DomainSuggestion{
			Name:        domainName,
			DisplayName: capitalize(domainName),
			Description: "Tables connected by foreign key relationships",
			Tables:      cluster,
			Confidence:  confidence,
			Reason:      fmt.Sprintf("%d tables connected by foreign keys", len(cluster)),
			Pattern:     "relationship_clustering",
		})

		_ = i // Avoid unused variable
	}

	return suggestions
}

// Helper functions

func calculatePatternConfidence(tables []string, pattern DomainPattern) float64 {
	if len(tables) == 0 {
		return 0.0
	}

	// Base confidence
	confidence := 0.6

	// Boost for multiple tables
	if len(tables) >= 2 {
		confidence += 0.1
	}
	if len(tables) >= 4 {
		confidence += 0.1
	}
	if len(tables) >= 6 {
		confidence += 0.1
	}

	// Cap at 0.95 (never 100% certain)
	if confidence > 0.95 {
		confidence = 0.95
	}

	return confidence
}

func extractPrefix(tableName string) string {
	// Extract prefix before first underscore
	parts := strings.Split(tableName, "_")
	if len(parts) > 1 {
		return parts[0]
	}
	return ""
}

func inferDomainNameFromCluster(tables []string) string {
	// Try to extract common prefix
	if len(tables) == 0 {
		return "domain"
	}

	commonPrefix := extractPrefix(tables[0])
	if commonPrefix != "" {
		// Check if all tables share this prefix
		allSharePrefix := true
		for _, table := range tables {
			if extractPrefix(table) != commonPrefix {
				allSharePrefix = false
				break
			}
		}
		if allSharePrefix {
			return commonPrefix
		}
	}

	// Fallback: use first table name without suffix
	firstTable := tables[0]
	parts := strings.Split(firstTable, "_")
	if len(parts) > 0 {
		return parts[0]
	}

	return "domain"
}

func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	first := s[0]
	if first >= 'a' && first <= 'z' {
		first = first - 32
	}
	return string(first) + s[1:]
}

func mergeSuggestions(suggestions []DomainSuggestion) []DomainSuggestion {
	// Group suggestions by name
	groups := make(map[string][]DomainSuggestion)
	for _, s := range suggestions {
		groups[s.Name] = append(groups[s.Name], s)
	}

	merged := []DomainSuggestion{}
	for _, group := range groups {
		if len(group) == 1 {
			merged = append(merged, group[0])
			continue
		}

		// Merge multiple suggestions with same name
		mergedSuggestion := group[0]
		tableSet := make(map[string]bool)

		// Collect all unique tables
		for _, s := range group {
			for _, table := range s.Tables {
				tableSet[table] = true
			}
		}

		// Convert to slice
		mergedSuggestion.Tables = []string{}
		for table := range tableSet {
			mergedSuggestion.Tables = append(mergedSuggestion.Tables, table)
		}

		// Average confidence
		totalConfidence := 0.0
		for _, s := range group {
			totalConfidence += s.Confidence
		}
		mergedSuggestion.Confidence = totalConfidence / float64(len(group))

		// Combine reasons
		mergedSuggestion.Reason = fmt.Sprintf("Matched by multiple strategies (%d)", len(group))

		merged = append(merged, mergedSuggestion)
	}

	return merged
}
