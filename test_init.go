package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/alfariiizi/vandor-cli/internal/generators"
)

func main() {
	// Get the current working directory
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current directory: %v\n", err)
		os.Exit(1)
	}

	// Template base path - use absolute path for now
	templateBasePath := "/home/alfarizi/dev/golang/vandor/alfariiizi-vandor/vandor-new-ddd/vandor-template-base"

	// Test project path
	testProjectPath := filepath.Join(cwd, "test-output", "my-test-project")

	// Clean up any existing test project
	os.RemoveAll(filepath.Join(cwd, "test-output"))

	// Initialize project
	opts := generators.InitProjectOptions{
		ProjectName:      "my-test-project",
		ModuleName:       "github.com/example/my-test-project",
		Architecture:     "hexagonal",
		TemplateBasePath: templateBasePath,
		TargetDir:        testProjectPath,
	}

	fmt.Println("🚀 Initializing test project...")
	fmt.Printf("Template: %s\n", templateBasePath)
	fmt.Printf("Target: %s\n", testProjectPath)
	fmt.Println()

	if err := generators.InitProject(opts); err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ Project initialized successfully!")
	fmt.Printf("📁 Project created at: %s\n", testProjectPath)
}
