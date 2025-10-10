package discovery

// DomainSuggestion represents a suggested domain based on heuristics
type DomainSuggestion struct {
	Name        string   // Suggested domain name (e.g., "identity", "catalog")
	DisplayName string   // Human-readable name (e.g., "Identity & Authentication")
	Description string   // What this domain does
	Tables      []string // Database tables that belong to this domain
	Confidence  float64  // Confidence score (0.0-1.0)
	Reason      string   // Why this grouping was suggested
	Pattern     string   // Pattern that matched (e.g., "auth_pattern", "prefix_grouping")
}

// DomainPattern represents a known business pattern
type DomainPattern struct {
	Name          string   // Pattern name (e.g., "identity", "ecommerce_order")
	DisplayName   string   // Human-readable name
	Description   string   // What this pattern represents
	TablePrefixes []string // Common table prefixes (e.g., ["user_", "auth_"])
	TableNames    []string // Common table names (e.g., ["users", "sessions"])
	Keywords      []string // Keywords to look for (e.g., ["auth", "login", "user"])
}

// TableRelationship represents a relationship between tables
type TableRelationship struct {
	FromTable  string // Source table
	ToTable    string // Target table
	ForeignKey string // Foreign key column
	Type       string // Relationship type (one-to-one, one-to-many, many-to-many)
}

// DiscoveryOptions holds options for domain discovery
type DiscoveryOptions struct {
	Tables        []string            // List of database tables
	Relationships []TableRelationship // Table relationships (optional)
	MinConfidence float64             // Minimum confidence score (default: 0.5)
	MaxDomains    int                 // Maximum number of domains to suggest (default: 10)
	UsePatterns   bool                // Use known business patterns (default: true)
	UseHeuristics bool                // Use heuristic analysis (default: true)
}

// ValidationResult represents domain validation feedback
type ValidationResult struct {
	IsValid     bool     // Whether the domain is valid
	Warnings    []string // Warning messages
	Suggestions []string // Suggestions for improvement
}
