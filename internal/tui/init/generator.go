package init

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/alfariiizi/vandor-cli/internal/generators"
	"github.com/alfariiizi/vandor-cli/internal/manifest"
	"github.com/alfariiizi/vandor-cli/internal/vpkg"
)

// ProjectConfig holds the configuration for project generation
type ProjectConfig struct {
	ProjectName string
	ModulePath  string
	Version     string
	Preset      *Preset
	OutputDir   string // Parent directory where project will be created
}

// GenerateProject generates a new project based on the configuration
func GenerateProject(config ProjectConfig) error {
	// Determine project directory
	projectDir := config.ProjectName
	if config.OutputDir != "" {
		projectDir = filepath.Join(config.OutputDir, config.ProjectName)
	}

	// Check if directory already exists
	if _, err := os.Stat(projectDir); err == nil {
		return fmt.Errorf("directory %s already exists", projectDir)
	}

	// Create project directory
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	// Initialize base template
	if err := initializeBaseTemplate(projectDir, config); err != nil {
		return fmt.Errorf("failed to initialize base template: %w", err)
	}

	// Initialize Go module
	if err := initializeGoModule(projectDir, config.ModulePath); err != nil {
		return fmt.Errorf("failed to initialize Go module: %w", err)
	}

	// Install VPKG packages if preset has components
	if config.Preset != nil && len(config.Preset.Components) > 0 {
		if err := installVPKGPackages(projectDir, config.Preset.Components); err != nil {
			return fmt.Errorf("failed to install VPKG packages: %w", err)
		}
	}

	// Generate vandor-config.yaml
	if err := generateVandorConfig(projectDir, config); err != nil {
		return fmt.Errorf("failed to generate vandor config: %w", err)
	}

	// Initialize git repository
	if err := initializeGitRepo(projectDir); err != nil {
		// Non-fatal: just warn
		fmt.Printf("Warning: failed to initialize git repository: %v\n", err)
	}

	// Generate example domain if preset has one
	if config.Preset != nil && config.Preset.ExampleDomain != "" {
		if err := generateExampleDomain(projectDir, config.Preset.ExampleDomain); err != nil {
			return fmt.Errorf("failed to generate example domain: %w", err)
		}
	}

	return nil
}

// initializeBaseTemplate creates the base directory structure
func initializeBaseTemplate(projectDir string, config ProjectConfig) error {
	// Try GitHub template first, fallback to local if needed
	templateBasePath := "../../vandor-template-base"

	// Check if local template exists
	if _, err := os.Stat(templateBasePath); os.IsNotExist(err) {
		// Local template doesn't exist, use GitHub template
		// Clone from GitHub to a temp directory
		tempDir, err := os.MkdirTemp("", "vandor-template-*")
		if err != nil {
			return fmt.Errorf("failed to create temp directory: %w", err)
		}
		defer os.RemoveAll(tempDir)

		// Clone the template repository
		gitURL := "https://github.com/alfariiizi/vandor-template-base.git"
		cmd := exec.Command("git", "clone", "--depth=1", gitURL, tempDir)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to clone template from %s: %w (is git installed?)", gitURL, err)
		}

		templateBasePath = tempDir
	}

	// Use the existing InitProject function from generators package
	opts := generators.InitProjectOptions{
		ProjectName:      config.ProjectName,
		ModuleName:       config.ModulePath,
		Architecture:     "hexagonal", // v0.1 only supports hexagonal
		TemplateBasePath: templateBasePath,
		TargetDir:        projectDir,
	}

	return generators.InitProject(opts)
}

// initializeGoModule initializes the Go module
func initializeGoModule(projectDir, modulePath string) error {
	// Check if go.mod already exists (from template)
	goModPath := filepath.Join(projectDir, "go.mod")
	if _, err := os.Stat(goModPath); err == nil {
		// go.mod exists, skip initialization
		// The template should have already set the correct module path
		return nil
	}

	// Initialize new go.mod
	cmd := exec.Command("go", "mod", "init", modulePath)
	cmd.Dir = projectDir
	return cmd.Run()
}

// installVPKGPackages installs VPKG packages
func installVPKGPackages(projectDir string, packages []string) error {
	// Change to project directory for installation
	originalDir, err := os.Getwd()
	if err != nil {
		return err
	}
	defer os.Chdir(originalDir)

	if err := os.Chdir(projectDir); err != nil {
		return err
	}

	// Install each package
	installer := vpkg.NewInstaller("https://github.com/vandor/vpkg-registry")
	for _, pkg := range packages {
		opts := vpkg.InstallOptions{
			Force:  false,
			DryRun: false,
		}

		if err := installer.InstallWithDependencies(pkg, opts); err != nil {
			return fmt.Errorf("failed to install %s: %w", pkg, err)
		}
	}

	return nil
}

// generateVandorConfig creates the vandor.yaml manifest file using the manifest package
func generateVandorConfig(projectDir string, config ProjectConfig) error {
	configPath := filepath.Join(projectDir, manifest.ManifestFileName)

	// Determine architecture
	architecture := "hexagonal"
	if config.Preset != nil && config.Preset.Architecture != "" {
		architecture = config.Preset.Architecture
	}

	// Get Go version
	goVersion := runtime.Version() // e.g., "go1.24.1"
	if len(goVersion) > 2 && goVersion[:2] == "go" {
		goVersion = goVersion[2:] // Remove "go" prefix
	}

	// Create new manifest
	m := manifest.NewManifest(config.ProjectName, config.ModulePath, architecture, goVersion)

	// Set template information
	templateSource := "github.com/vandor/vandor-template-hexagonal"
	templateVersion := "v0.1.0"
	if config.Preset != nil {
		templateType := config.Preset.Architecture
		if templateType == "" {
			templateType = "hexagonal"
		}
		m.SetTemplateSource(templateSource, templateVersion, templateType)
	}

	// Set metadata
	m.SetMetadata("generated_by", "vandor-cli")
	m.SetMetadata("cli_version", "0.1.0") // TODO: Pass version from caller
	if config.Preset != nil {
		m.SetMetadata("preset", config.Preset.Name)
	}

	// Add VPKG packages if any
	if config.Preset != nil && len(config.Preset.Components) > 0 {
		for _, comp := range config.Preset.Components {
			// Determine package type (assume fx-module for now)
			pkgType := "fx-module"
			tags := []string{}

			// Extract category from package name
			for idx := 0; idx < len(comp); idx++ {
				if comp[idx] == '/' {
					category := comp[:idx]
					tags = append(tags, category)
					break
				}
			}

			m.AddVPKGPackage(comp, "1.0.0", pkgType, tags)
		}
	}

	// Add example domain if specified
	if config.Preset != nil && config.Preset.ExampleDomain != "" {
		m.AddDomain(config.Preset.ExampleDomain, "Example domain for getting started")
	}

	// Save manifest
	return manifest.Save(m, configPath)
}

// initializeGitRepo initializes a git repository
func initializeGitRepo(projectDir string) error {
	cmd := exec.Command("git", "init")
	cmd.Dir = projectDir
	return cmd.Run()
}

// generateExampleDomain generates an example domain
func generateExampleDomain(projectDir, domainName string) error {
	// Change to project directory for generation
	originalDir, err := os.Getwd()
	if err != nil {
		return err
	}
	defer os.Chdir(originalDir)

	if err := os.Chdir(projectDir); err != nil {
		return err
	}

	// Use the existing GenerateDomain function
	return generators.GenerateDomain(domainName)
}
