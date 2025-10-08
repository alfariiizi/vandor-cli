package init

import (
	"fmt"
	"strings"
)

// renderProjectInfo renders the project information input screen
func (m Model) renderProjectInfo() string {
	var b strings.Builder

	// Title
	b.WriteString(titleStyle.Render("🚀 Vandor Project Initializer"))
	b.WriteString("\n\n")

	// Progress indicator
	progress := fmt.Sprintf("Step 1 of 3: Project Information (%d/3)", m.currentInput+1)
	b.WriteString(dimStyle.Render(progress))
	b.WriteString("\n\n")

	// Current input prompt
	switch m.currentInput {
	case 0:
		b.WriteString(labelStyle.Render("Project name:"))
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("This will be the directory name for your project"))
		b.WriteString("\n\n")
		b.WriteString(m.textInput.View())

	case 1:
		b.WriteString(labelStyle.Render("Go module path:"))
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("Example: github.com/username/project"))
		b.WriteString("\n\n")
		b.WriteString(m.textInput.View())

	case 2:
		b.WriteString(labelStyle.Render("Project version:"))
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("Semantic version (press Enter for default: 0.1.0)"))
		b.WriteString("\n\n")
		b.WriteString(m.textInput.View())
	}

	// Help text
	b.WriteString("\n\n")
	b.WriteString(helpStyle.Render("enter: continue • esc: back • ctrl+c: quit"))

	return b.String()
}

// renderPresetSelection renders the preset selection screen
func (m Model) renderPresetSelection() string {
	var b strings.Builder

	// Title
	b.WriteString(titleStyle.Render("🚀 Vandor Project Initializer"))
	b.WriteString("\n\n")

	// Progress indicator
	b.WriteString(dimStyle.Render("Step 2 of 3: Choose Preset"))
	b.WriteString("\n\n")

	// Info about presets
	b.WriteString(infoStyle.Render("All presets use Hexagonal Architecture (Ports & Adapters)"))
	b.WriteString("\n")
	b.WriteString(dimStyle.Render("You can add more components later using 'vandor vpkg add <package>'"))
	b.WriteString("\n\n")

	// Preset list
	b.WriteString(m.list.View())

	// Help text
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("↑/↓: navigate • enter: select • esc: back • ctrl+c: quit"))

	return b.String()
}

// renderSummary renders the summary/confirmation screen
func (m Model) renderSummary() string {
	var b strings.Builder

	// Title
	b.WriteString(titleStyle.Render("📦 Project Summary"))
	b.WriteString("\n\n")

	// Progress indicator
	b.WriteString(dimStyle.Render("Step 3 of 3: Review & Confirm"))
	b.WriteString("\n\n")

	// Project details box
	var summary strings.Builder
	summary.WriteString(labelStyle.Render("Project Details:"))
	summary.WriteString("\n\n")

	summary.WriteString(fmt.Sprintf("  %s  %s\n", dimStyle.Render("Name:"), valueStyle.Render(m.projectName)))
	summary.WriteString(fmt.Sprintf("  %s  %s\n", dimStyle.Render("Module:"), valueStyle.Render(m.modulePath)))
	summary.WriteString(fmt.Sprintf("  %s  %s\n", dimStyle.Render("Version:"), valueStyle.Render(m.version)))
	summary.WriteString(fmt.Sprintf("  %s  %s\n", dimStyle.Render("Architecture:"), valueStyle.Render("Hexagonal")))

	if m.selectedPreset != nil {
		summary.WriteString(fmt.Sprintf("  %s  %s\n", dimStyle.Render("Preset:"), valueStyle.Render(m.selectedPreset.DisplayName)))

		// Components
		if len(m.selectedPreset.Components) > 0 {
			summary.WriteString("\n")
			summary.WriteString(labelStyle.Render("Components to Install:"))
			summary.WriteString("\n")
			for _, comp := range m.selectedPreset.Components {
				summary.WriteString(fmt.Sprintf("  %s %s\n", successStyle.Render("→"), infoStyle.Render(comp)))
			}
		} else {
			summary.WriteString("\n")
			summary.WriteString(dimStyle.Render("  No components (minimal template)"))
			summary.WriteString("\n")
		}

		// Example domain
		if m.selectedPreset.ExampleDomain != "" {
			summary.WriteString("\n")
			summary.WriteString(labelStyle.Render("Example Domain:"))
			summary.WriteString("\n")
			summary.WriteString(fmt.Sprintf("  %s %s\n", successStyle.Render("→"), infoStyle.Render(m.selectedPreset.ExampleDomain)))
		}
	}

	b.WriteString(boxStyle.Render(summary.String()))
	b.WriteString("\n\n")

	// Confirmation prompt
	b.WriteString(sectionStyle.Render("Generate project with these settings?"))
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("enter: generate • esc: back • ctrl+c: cancel"))

	return b.String()
}

// renderGeneration renders the project generation progress screen
func (m Model) renderGeneration() string {
	var b strings.Builder

	// Title
	b.WriteString(titleStyle.Render("✨ Creating Your Project"))
	b.WriteString("\n\n")

	// Generation steps
	for i, step := range m.generationSteps {
		var icon string
		var style = dimStyle

		if step.Done {
			icon = "✓"
			style = successStyle
		} else if i == m.currentGenStep && !m.generationDone {
			icon = m.spinner.View()
			style = infoStyle
		} else {
			icon = "○"
			style = dimStyle
		}

		b.WriteString(fmt.Sprintf("  %s %s\n", style.Render(icon), style.Render(step.Name)))

		// Show error if any
		if step.Error != nil {
			b.WriteString(fmt.Sprintf("    %s\n", errorStyle.Render(fmt.Sprintf("Error: %v", step.Error))))
		}
	}

	b.WriteString("\n")

	if !m.generationDone {
		b.WriteString(dimStyle.Render("Please wait..."))
	} else {
		b.WriteString(successStyle.Render("Generation complete! Press enter to continue."))
	}

	return b.String()
}

// renderComplete renders the completion screen
func (m Model) renderComplete() string {
	var b strings.Builder

	if m.err != nil {
		// Error case
		b.WriteString(titleStyle.Render("❌ Project Generation Failed"))
		b.WriteString("\n\n")
		b.WriteString(errorStyle.Render(fmt.Sprintf("Error: %v", m.err)))
		b.WriteString("\n\n")
		b.WriteString(helpStyle.Render("Press enter or esc to exit"))
		return b.String()
	}

	// Success case
	b.WriteString(titleStyle.Render("🎉 Project Created Successfully!"))
	b.WriteString("\n\n")

	// Project location
	b.WriteString(sectionStyle.Render(fmt.Sprintf("📁 Project: ./%s", m.projectName)))
	b.WriteString("\n\n")

	// Next steps
	b.WriteString(labelStyle.Render("📚 Next Steps:"))
	b.WriteString("\n\n")

	b.WriteString(fmt.Sprintf("  %s Navigate to your project:\n", successStyle.Render("1.")))
	b.WriteString(fmt.Sprintf("     %s\n\n", valueStyle.Render(fmt.Sprintf("cd %s", m.projectName))))

	if m.selectedPreset != nil && len(m.selectedPreset.Components) > 0 {
		b.WriteString(fmt.Sprintf("  %s Review the installed components:\n", successStyle.Render("2.")))
		b.WriteString(fmt.Sprintf("     %s\n\n", valueStyle.Render("ls internal/vpkg/")))

		if m.selectedPreset.ExampleDomain != "" {
			b.WriteString(fmt.Sprintf("  %s Check the example domain:\n", successStyle.Render("3.")))
			b.WriteString(fmt.Sprintf("     %s\n\n", valueStyle.Render(fmt.Sprintf("ls internal/domain/%s/", m.selectedPreset.ExampleDomain))))
		}

		b.WriteString(fmt.Sprintf("  %s Start development:\n", successStyle.Render("4.")))
		b.WriteString(fmt.Sprintf("     %s\n\n", valueStyle.Render("task run:dev")))
	} else {
		// Minimal preset
		b.WriteString(fmt.Sprintf("  %s Add components as needed:\n", successStyle.Render("2.")))
		b.WriteString(fmt.Sprintf("     %s\n", valueStyle.Render("vandor vpkg add transport/http")))
		b.WriteString(fmt.Sprintf("     %s\n\n", valueStyle.Render("vandor vpkg add storage/postgres")))

		b.WriteString(fmt.Sprintf("  %s Create your first domain:\n", successStyle.Render("3.")))
		b.WriteString(fmt.Sprintf("     %s\n\n", valueStyle.Render("vandor add domain user")))

		b.WriteString(fmt.Sprintf("  %s Start development:\n", successStyle.Render("4.")))
		b.WriteString(fmt.Sprintf("     %s\n\n", valueStyle.Render("task run:dev")))
	}

	// Documentation link
	b.WriteString(fmt.Sprintf("\n%s\n", dimStyle.Render("📖 Documentation: https://docs.vandor.dev")))
	b.WriteString(fmt.Sprintf("%s\n\n", dimStyle.Render("💬 Community: https://discord.gg/vandor")))

	b.WriteString(helpStyle.Render("Press enter to exit"))

	return b.String()
}
