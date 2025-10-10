package seed

import (
	"fmt"
)

func RegenerateSeed() error {
	// Seeds are individual files that don't require a registry file
	// Each seed is self-contained and executed independently
	// No code generation needed for seeds
	fmt.Printf("✅ Seeds are up to date (no registry generation needed)\n")
	return nil
}
