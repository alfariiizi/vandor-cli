package scheduler

import (
	"fmt"
)

func RegenerateScheduler() error {
	// Schedulers are individual files that don't require a registry file
	// Each scheduler is self-contained and registered independently
	// No code generation needed for schedulers
	fmt.Printf("✅ Schedulers are up to date (no registry generation needed)\n")
	return nil
}
