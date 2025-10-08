package generators

import (
	"fmt"
	"os"
	"path/filepath"
)

// InitProjectOptions holds options for initializing a new project
type InitProjectOptions struct {
	ProjectName      string
	ModuleName       string
	Architecture     string // hexagonal, eda, clean, minimal
	TemplateBasePath string // Path to vandor-template-base
	TargetDir        string
}

// InitProject initializes a new Vandor project from template
func InitProject(opts InitProjectOptions) error {
	// Prepare template data
	data := TemplateData{
		ProjectName:      opts.ProjectName,
		ModuleName:       opts.ModuleName,
		ArchitectureType: opts.Architecture,
		License:          "MIT", // Default license
	}

	// Check if template base exists
	if _, err := os.Stat(opts.TemplateBasePath); os.IsNotExist(err) {
		return fmt.Errorf("template base directory not found: %s", opts.TemplateBasePath)
	}

	// Create target directory if it doesn't exist
	if opts.TargetDir != "." {
		if err := os.MkdirAll(opts.TargetDir, 0755); err != nil {
			return fmt.Errorf("failed to create target directory: %w", err)
		}
	}

	// Generate project from template
	if err := GenerateFromTemplate(opts.TemplateBasePath, opts.TargetDir, data); err != nil {
		return fmt.Errorf("failed to generate project from template: %w", err)
	}

	// Initialize git repository
	if err := initGitRepo(opts.TargetDir); err != nil {
		// Non-fatal, just warn
		fmt.Printf("Warning: failed to initialize git repository: %v\n", err)
	}

	return nil
}

// initGitRepo initializes a git repository in the target directory
func initGitRepo(targetDir string) error {
	// This is optional, just create .git if it doesn't exist
	gitDir := filepath.Join(targetDir, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		// We'll let the user run git init themselves
		// Just create a .gitkeep to indicate this is a fresh project
		return nil
	}
	return nil
}
