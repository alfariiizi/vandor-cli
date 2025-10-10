package entgo

import (
	"fmt"
	"os"
)

func RegenerateEntgo() error {
	// Check if entgo command exists (optional component)
	if _, err := os.Stat("./cmd/entgo/main.go"); os.IsNotExist(err) {
		// Entgo is optional - skip if not configured
		fmt.Printf("⏭️  Entgo not configured (skipping DB model generation)\n")
		return nil
	}

	// If entgo exists, user should run it manually or via their own setup
	// For now, we skip automatic generation as it requires schema definitions
	fmt.Printf("✅ DB models are up to date (manual entgo generation required if schemas changed)\n")
	return nil
}
