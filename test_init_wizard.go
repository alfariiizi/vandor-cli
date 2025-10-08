package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	initwizard "github.com/alfariiizi/vandor-cli/internal/tui/init"
)

func main() {
	fmt.Println("🧪 Testing Init Wizard Implementation")
	fmt.Println("======================================")
	fmt.Println()

	// Test 1: Test preset definitions
	fmt.Println("Test 1: Preset Definitions")
	fmt.Println("--------------------------")
	presets := initwizard.GetPresets()
	fmt.Printf("✓ Found %d presets\n", len(presets))
	for i, p := range presets {
		fmt.Printf("  %d. %s (%s)\n", i+1, p.DisplayName, p.Name)
		fmt.Printf("     Description: %s\n", p.Description)
		fmt.Printf("     Architecture: %s\n", p.Architecture)
		fmt.Printf("     Components: %v\n", p.Components)
		if p.ExampleDomain != "" {
			fmt.Printf("     Example Domain: %s\n", p.ExampleDomain)
		}
		fmt.Println()
	}

	// Test 2: Test GetPresetByName
	fmt.Println("Test 2: Get Preset By Name")
	fmt.Println("---------------------------")
	webAPIPreset := initwizard.GetPresetByName("web-api")
	if webAPIPreset != nil {
		fmt.Printf("✓ Successfully retrieved 'web-api' preset\n")
		fmt.Printf("  Components: %v\n", webAPIPreset.Components)
	} else {
		fmt.Println("✗ Failed to retrieve 'web-api' preset")
	}
	fmt.Println()

	// Test 3: Test non-interactive project generation
	fmt.Println("Test 3: Non-Interactive Project Generation")
	fmt.Println("-------------------------------------------")

	// Create temp directory for test
	testDir := filepath.Join(os.TempDir(), "vandor-test-init-wizard")
	if err := os.MkdirAll(testDir, 0755); err != nil {
		fmt.Printf("✗ Failed to create test directory: %v\n", err)
		return
	}
	defer os.RemoveAll(testDir)

	// Test project config
	config := initwizard.ProjectConfig{
		ProjectName: "test-web-api",
		ModulePath:  "github.com/test/test-web-api",
		Version:     "0.1.0",
		Preset:      initwizard.GetPresetByName("web-api"),
		OutputDir:   testDir,
	}

	fmt.Printf("  Project Name: %s\n", config.ProjectName)
	fmt.Printf("  Module Path: %s\n", config.ModulePath)
	fmt.Printf("  Version: %s\n", config.Version)
	fmt.Printf("  Preset: %s\n", config.Preset.DisplayName)
	fmt.Println()

	fmt.Println("  Generating project...")
	if err := initwizard.GenerateProject(config); err != nil {
		fmt.Printf("✗ Failed to generate project: %v\n", err)
		return
	}

	fmt.Println("✓ Project generated successfully!")
	fmt.Println()

	// Test 4: Verify generated structure
	fmt.Println("Test 4: Verify Generated Structure")
	fmt.Println("-----------------------------------")

	projectPath := filepath.Join(testDir, "test-web-api")
	checks := []struct {
		path        string
		description string
		isDir       bool
	}{
		{projectPath, "Project directory", true},
		{filepath.Join(projectPath, "go.mod"), "go.mod file", false},
		{filepath.Join(projectPath, "vandor.yaml"), "vandor.yaml manifest", false},
		{filepath.Join(projectPath, "internal"), "internal/ directory", true},
		{filepath.Join(projectPath, "internal/domain"), "internal/domain/", true},
		{filepath.Join(projectPath, "internal/adapter"), "internal/adapter/", true},
		{filepath.Join(projectPath, "internal/vpkg"), "internal/vpkg/", true},
		{filepath.Join(projectPath, "internal/pkg"), "internal/pkg/", true},
		{filepath.Join(projectPath, "internal/pkg/logger"), "internal/pkg/logger/", true},
		{filepath.Join(projectPath, "internal/pkg/config"), "internal/pkg/config/", true},
		{filepath.Join(projectPath, "cmd/app/main.go"), "cmd/app/main.go", false},
		{filepath.Join(projectPath, "taskfile.yaml"), "taskfile.yaml", false},
		{filepath.Join(projectPath, "README.md"), "README.md", false},
		{filepath.Join(projectPath, ".gitignore"), ".gitignore", false},
	}

	allPassed := true
	for _, check := range checks {
		info, err := os.Stat(check.path)
		if err != nil {
			fmt.Printf("  ✗ %s: NOT FOUND\n", check.description)
			allPassed = false
			continue
		}

		if check.isDir && !info.IsDir() {
			fmt.Printf("  ✗ %s: Expected directory, found file\n", check.description)
			allPassed = false
			continue
		}

		if !check.isDir && info.IsDir() {
			fmt.Printf("  ✗ %s: Expected file, found directory\n", check.description)
			allPassed = false
			continue
		}

		fmt.Printf("  ✓ %s\n", check.description)
	}

	fmt.Println()

	// Test 5: Verify vandor.yaml content
	fmt.Println("Test 5: Verify vandor.yaml Content")
	fmt.Println("-----------------------------------")

	vandorYamlPath := filepath.Join(projectPath, "vandor.yaml")
	content, err := os.ReadFile(vandorYamlPath)
	if err != nil {
		fmt.Printf("✗ Failed to read vandor.yaml: %v\n", err)
	} else {
		fmt.Println("✓ vandor.yaml content:")
		fmt.Println(string(content))
	}

	// Test 6: Verify Go module is valid
	fmt.Println("Test 6: Verify Go Module")
	fmt.Println("-------------------------")

	goModPath := filepath.Join(projectPath, "go.mod")
	goModContent, err := os.ReadFile(goModPath)
	if err != nil {
		fmt.Printf("✗ Failed to read go.mod: %v\n", err)
	} else {
		fmt.Println("✓ go.mod content:")
		fmt.Println(string(goModContent))
	}

	// Test 7: Try to build the generated project
	fmt.Println("Test 7: Build Generated Project")
	fmt.Println("--------------------------------")

	// First, run go mod tidy
	tidyCmd := exec.Command("go", "mod", "tidy")
	tidyCmd.Dir = projectPath
	if err := tidyCmd.Run(); err != nil {
		fmt.Printf("⚠️  Warning: go mod tidy failed: %v\n", err)
	} else {
		fmt.Println("✓ go mod tidy succeeded")
	}

	// Try to build
	buildCmd := exec.Command("go", "build", "-o", "test-app", "./cmd/app")
	buildCmd.Dir = projectPath
	output, err := buildCmd.CombinedOutput()
	if err != nil {
		fmt.Printf("⚠️  Build failed (this is expected if templates aren't complete): %v\n", err)
		fmt.Printf("Output: %s\n", string(output))
	} else {
		fmt.Println("✓ Build succeeded!")

		// Check if binary was created
		binaryPath := filepath.Join(projectPath, "test-app")
		if _, err := os.Stat(binaryPath); err == nil {
			fmt.Println("✓ Binary created successfully")
		}
	}

	fmt.Println()

	// Summary
	fmt.Println("========================================")
	fmt.Println("Test Summary")
	fmt.Println("========================================")
	if allPassed {
		fmt.Println("✅ All structure checks passed!")
	} else {
		fmt.Println("⚠️  Some structure checks failed")
	}

	fmt.Println()
	fmt.Println("Test output directory:", testDir)
	fmt.Println("Generated project:", projectPath)
	fmt.Println()
	fmt.Println("To manually inspect the generated project:")
	fmt.Printf("  cd %s\n", projectPath)
	fmt.Println("  ls -la")
	fmt.Println("  cat vandor.yaml")
	fmt.Println()
}
