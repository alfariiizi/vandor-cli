package job

import (
	"fmt"

	"github.com/alfariiizi/vandor-cli/internal/generators"
)

func RegenerateJob() error {
	// Use native Go regeneration logic
	if err := generators.GenerateJobRegistry(); err != nil {
		return fmt.Errorf("failed to regenerate jobs: %w", err)
	}

	return nil
}
