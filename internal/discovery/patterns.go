package discovery

// GetKnownPatterns returns a list of known business domain patterns
func GetKnownPatterns() []DomainPattern {
	return []DomainPattern{
		// Identity & Authentication
		{
			Name:          "identity",
			DisplayName:   "Identity & Authentication",
			Description:   "User management, authentication, and authorization",
			TablePrefixes: []string{"user_", "auth_", "account_"},
			TableNames:    []string{"users", "profiles", "sessions", "tokens", "credentials", "roles", "permissions", "memberships", "invitations"},
			Keywords:      []string{"user", "auth", "login", "session", "token", "credential", "role", "permission", "profile", "account"},
		},

		// Content Management
		{
			Name:          "content",
			DisplayName:   "Content Management",
			Description:   "Posts, articles, pages, and media management",
			TablePrefixes: []string{"post_", "article_", "page_", "media_"},
			TableNames:    []string{"posts", "articles", "pages", "comments", "media", "attachments", "documents", "files", "images"},
			Keywords:      []string{"post", "article", "page", "comment", "media", "attachment", "document", "file", "image", "content"},
		},

		// E-commerce Catalog
		{
			Name:          "catalog",
			DisplayName:   "Product Catalog",
			Description:   "Product listings, categories, and search",
			TablePrefixes: []string{"product_", "catalog_"},
			TableNames:    []string{"products", "categories", "brands", "attributes", "variants", "product_images", "product_categories"},
			Keywords:      []string{"product", "catalog", "category", "brand", "sku", "inventory", "variant", "attribute"},
		},

		// E-commerce Orders
		{
			Name:          "order",
			DisplayName:   "Order Management",
			Description:   "Order processing, payments, and fulfillment",
			TablePrefixes: []string{"order_", "payment_", "invoice_"},
			TableNames:    []string{"orders", "order_items", "payments", "invoices", "transactions", "carts", "cart_items", "shipments", "order_status"},
			Keywords:      []string{"order", "payment", "invoice", "transaction", "cart", "checkout", "shipment", "fulfillment"},
		},

		// Inventory Management
		{
			Name:          "inventory",
			DisplayName:   "Inventory Management",
			Description:   "Stock management and warehouse operations",
			TablePrefixes: []string{"stock_", "warehouse_", "inventory_"},
			TableNames:    []string{"inventory", "stock", "warehouses", "stock_movements", "stock_levels"},
			Keywords:      []string{"inventory", "stock", "warehouse", "quantity", "movement", "level"},
		},

		// Social Features
		{
			Name:          "social",
			DisplayName:   "Social Interactions",
			Description:   "Likes, follows, shares, and social connections",
			TablePrefixes: []string{"social_"},
			TableNames:    []string{"likes", "follows", "followers", "following", "shares", "favorites", "bookmarks", "reactions"},
			Keywords:      []string{"like", "follow", "share", "favorite", "bookmark", "reaction", "friend", "connection"},
		},

		// Messaging & Communication
		{
			Name:          "messaging",
			DisplayName:   "Messaging & Communication",
			Description:   "Direct messages, notifications, and real-time communication",
			TablePrefixes: []string{"message_", "notification_", "chat_"},
			TableNames:    []string{"messages", "conversations", "notifications", "chats", "channels", "threads"},
			Keywords:      []string{"message", "notification", "conversation", "chat", "channel", "thread", "communication"},
		},

		// Reviews & Ratings
		{
			Name:          "review",
			DisplayName:   "Reviews & Ratings",
			Description:   "Customer reviews, ratings, and feedback",
			TablePrefixes: []string{"review_", "rating_"},
			TableNames:    []string{"reviews", "ratings", "feedback", "testimonials"},
			Keywords:      []string{"review", "rating", "feedback", "testimonial", "star", "score"},
		},

		// Billing & Subscriptions
		{
			Name:          "billing",
			DisplayName:   "Billing & Subscriptions",
			Description:   "Subscription management, invoicing, and billing",
			TablePrefixes: []string{"subscription_", "billing_", "plan_"},
			TableNames:    []string{"subscriptions", "plans", "invoices", "billing_cycles", "payment_methods", "charges"},
			Keywords:      []string{"subscription", "plan", "billing", "invoice", "charge", "recurring", "payment_method"},
		},

		// Analytics & Reporting
		{
			Name:          "analytics",
			DisplayName:   "Analytics & Reporting",
			Description:   "Metrics, analytics, and reporting",
			TablePrefixes: []string{"analytics_", "metric_", "report_"},
			TableNames:    []string{"events", "metrics", "analytics", "reports", "logs", "audit_logs", "activity_logs"},
			Keywords:      []string{"analytics", "metric", "event", "report", "log", "audit", "activity", "tracking"},
		},

		// Workspace & Collaboration
		{
			Name:          "workspace",
			DisplayName:   "Workspace & Collaboration",
			Description:   "Projects, tasks, teams, and collaboration",
			TablePrefixes: []string{"project_", "task_", "team_"},
			TableNames:    []string{"projects", "tasks", "teams", "workspaces", "organizations", "boards", "sprints"},
			Keywords:      []string{"project", "task", "team", "workspace", "organization", "board", "sprint", "collaboration"},
		},

		// Integration & API
		{
			Name:          "integration",
			DisplayName:   "Integration & API",
			Description:   "API keys, webhooks, and third-party integrations",
			TablePrefixes: []string{"api_", "webhook_", "integration_"},
			TableNames:    []string{"api_keys", "webhooks", "integrations", "oauth_clients", "access_tokens"},
			Keywords:      []string{"api", "webhook", "integration", "oauth", "token", "key", "external"},
		},

		// Shipping & Fulfillment
		{
			Name:          "shipping",
			DisplayName:   "Shipping & Fulfillment",
			Description:   "Shipping, delivery, and logistics",
			TablePrefixes: []string{"shipping_", "delivery_", "shipment_"},
			TableNames:    []string{"shipments", "shipping_addresses", "deliveries", "tracking", "carriers"},
			Keywords:      []string{"shipping", "delivery", "shipment", "tracking", "carrier", "logistics", "fulfillment"},
		},
	}
}

// MatchTableToPatterns matches a table name against known patterns
func MatchTableToPatterns(tableName string) []DomainPattern {
	patterns := GetKnownPatterns()
	matches := []DomainPattern{}

	tableNameLower := toLower(tableName)

	for _, pattern := range patterns {
		matched := false

		// Check exact table name match
		for _, name := range pattern.TableNames {
			if tableNameLower == toLower(name) {
				matched = true
				break
			}
		}

		if !matched {
			// Check prefix match
			for _, prefix := range pattern.TablePrefixes {
				if hasPrefix(tableNameLower, toLower(prefix)) {
					matched = true
					break
				}
			}
		}

		if !matched {
			// Check keyword match
			for _, keyword := range pattern.Keywords {
				if contains(tableNameLower, toLower(keyword)) {
					matched = true
					break
				}
			}
		}

		if matched {
			matches = append(matches, pattern)
		}
	}

	return matches
}

// Helper functions
func toLower(s string) string {
	// Simple lowercase conversion
	result := ""
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			result += string(r + 32)
		} else {
			result += string(r)
		}
	}
	return result
}

func hasPrefix(s, prefix string) bool {
	if len(prefix) > len(s) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if s[i] != prefix[i] {
			return false
		}
	}
	return true
}

func contains(s, substr string) bool {
	if len(substr) > len(s) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
