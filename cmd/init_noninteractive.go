package cmd

import (
	"fmt"
	"strings"

	initwizard "github.com/alfariiizi/vandor-cli/internal/tui/init"
	"github.com/alfariiizi/vandor-cli/internal/theme"
)

// runNonInteractiveInit runs the init in non-interactive mode using flags
func runNonInteractiveInit(projectName string) error {
	styles := theme.GetCurrentStyles()

	// Validate required flags
	if projectName == "" {
		return fmt.Errorf("project name is required in non-interactive mode")
	}

	if moduleFlag == "" {
		return fmt.Errorf("--module flag is required in non-interactive mode")
	}

	// Get preset (default to web-api if not specified)
	presetName := presetFlag
	if presetName == "" {
		presetName = "web-api"
	}

	// Validate and get preset
	preset := initwizard.GetPresetByName(presetName)
	if preset == nil {
		return fmt.Errorf("invalid preset: %s. Valid presets: web-api, microservice, minimal", presetName)
	}

	// Use default version if not provided
	version := versionFlag
	if version == "" {
		version = "0.1.0"
	}

	// Display configuration
	fmt.Println(styles.Title.Render("🚀 Vandor Project Initializer"))
	fmt.Println()
	fmt.Println(styles.Info.Render("Running in non-interactive mode..."))
	fmt.Println()

	fmt.Println(styles.Item.Render(fmt.Sprintf("Project name:  %s", projectName)))
	fmt.Println(styles.Item.Render(fmt.Sprintf("Module path:   %s", moduleFlag)))
	fmt.Println(styles.Item.Render(fmt.Sprintf("Version:       %s", version)))
	fmt.Println(styles.Item.Render(fmt.Sprintf("Preset:        %s", preset.DisplayName)))
	fmt.Println(styles.Item.Render(fmt.Sprintf("Architecture:  %s", preset.Architecture)))

	if len(preset.Components) > 0 {
		fmt.Println()
		fmt.Println(styles.Item.Render("Components:"))
		for _, comp := range preset.Components {
			fmt.Println(styles.Item.Render(fmt.Sprintf("  - %s", comp)))
		}
	}

	fmt.Println()
	fmt.Println(styles.Info.Render("✨ Generating project..."))
	fmt.Println()

	// Create project configuration
	config := initwizard.ProjectConfig{
		ProjectName: projectName,
		ModulePath:  moduleFlag,
		Version:     version,
		Preset:      preset,
	}

	// Generate project
	if err := initwizard.GenerateProject(config); err != nil {
		fmt.Println(styles.Error.Render(fmt.Sprintf("❌ Failed to generate project: %v", err)))
		return err
	}

	// Success message
	fmt.Println(styles.Success.Render("✅ Project created successfully!"))
	fmt.Println()
	fmt.Println(styles.Item.Render(fmt.Sprintf("📁 Location: ./%s", projectName)))
	fmt.Println()
	fmt.Println(styles.Item.Render("📚 Next steps:"))
	fmt.Println(styles.Item.Render(fmt.Sprintf("  1. cd %s", projectName)))

	if len(preset.Components) > 0 {
		fmt.Println(styles.Item.Render("  2. Review installed components: ls internal/vpkg/"))
		if preset.ExampleDomain != "" {
			fmt.Println(styles.Item.Render(fmt.Sprintf("  3. Check example domain: ls internal/domain/%s/", preset.ExampleDomain)))
			fmt.Println(styles.Item.Render("  4. Start development: task run:dev"))
		} else {
			fmt.Println(styles.Item.Render("  3. Start development: task run:dev"))
		}
	} else {
		fmt.Println(styles.Item.Render("  2. Add components: vandor vpkg add transport/http"))
		fmt.Println(styles.Item.Render("  3. Create domain: vandor add domain user"))
		fmt.Println(styles.Item.Render("  4. Start development: task run:dev"))
	}

	fmt.Println()
	fmt.Println(styles.Help.Render("Happy coding! 🚀"))

	return nil
}

// runInit is the main entry point that decides between interactive and non-interactive mode
func runInit(args []string) error {
	// Get project name from args if provided
	var projectName string
	if len(args) > 0 {
		projectName = strings.TrimSpace(args[0])
	}

	// Determine mode: non-interactive if flag is set or if all required flags are provided
	isNonInteractive := nonInteractive ||
		(projectName != "" && moduleFlag != "" && presetFlag != "")

	if isNonInteractive {
		// Non-interactive mode
		if projectName == "" {
			return fmt.Errorf("project name is required in non-interactive mode")
		}
		return runNonInteractiveInit(projectName)
	}

	// Interactive mode (default)
	return runInteractiveInit()
}
