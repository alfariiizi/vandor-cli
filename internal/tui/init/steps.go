package init

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// presetItem implements list.Item for preset selection
type presetItem struct {
	preset Preset
}

func (i presetItem) FilterValue() string { return i.preset.DisplayName }
func (i presetItem) Title() string       { return i.preset.DisplayName }
func (i presetItem) Description() string { return i.preset.Description }

// updateStep handles step-specific updates
func (m Model) updateStep(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch m.step {
	case StepProjectInfo:
		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd

	case StepPresetSelection:
		m.list, cmd = m.list.Update(msg)
		return m, cmd

	default:
		return m, nil
	}
}

// handleEnter processes the Enter key for each step
func (m Model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.step {
	case StepProjectInfo:
		return m.handleProjectInfoSubmit()
	case StepPresetSelection:
		return m.handlePresetSelection()
	case StepSummary:
		return m.startGeneration()
	case StepComplete:
		m.quitting = true
		return m, tea.Quit
	default:
		return m, nil
	}
}

// handleBack navigates to the previous step
func (m Model) handleBack() (tea.Model, tea.Cmd) {
	switch m.step {
	case StepPresetSelection:
		// Go back to project info
		m.step = StepProjectInfo
		m.currentInput = 0
		m.textInput.SetValue(m.projectName)
		m.textInput.Focus()
		return m, nil

	case StepSummary:
		// Go back to preset selection
		m.step = StepPresetSelection
		m.list = m.createPresetList()
		return m, nil

	case StepComplete:
		// Allow quitting from complete screen
		m.quitting = true
		return m, tea.Quit

	default:
		return m, nil
	}
}

// handleProjectInfoSubmit handles submission of project information
func (m Model) handleProjectInfoSubmit() (tea.Model, tea.Cmd) {
	value := strings.TrimSpace(m.textInput.Value())

	switch m.currentInput {
	case 0: // Project name
		if value == "" {
			return m, nil // Don't proceed with empty name
		}
		m.projectName = value
		m.currentInput++
		m.textInput.SetValue("")
		m.textInput.Placeholder = "github.com/username/my-project"
		return m, nil

	case 1: // Module path
		if value == "" {
			return m, nil // Don't proceed with empty module
		}
		m.modulePath = value
		m.currentInput++
		m.textInput.SetValue(m.version)
		m.textInput.Placeholder = "0.1.0"
		return m, nil

	case 2: // Version
		if value == "" {
			value = "0.1.0" // Use default if empty
		}
		m.version = value

		// Move to preset selection
		m.step = StepPresetSelection
		m.list = m.createPresetList()
		m.textInput.Blur()
		return m, nil

	default:
		return m, nil
	}
}

// createPresetList creates the list of presets
func (m Model) createPresetList() list.Model {
	presets := GetPresets()
	items := make([]list.Item, len(presets))
	for i, p := range presets {
		items[i] = presetItem{preset: p}
	}

	delegate := list.NewDefaultDelegate()
	l := list.New(items, delegate, m.width, 12)
	l.Title = "Choose your starting point:"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = titleStyle
	l.Styles.HelpStyle = helpStyle

	return l
}

// handlePresetSelection handles preset selection
func (m Model) handlePresetSelection() (tea.Model, tea.Cmd) {
	i, ok := m.list.SelectedItem().(presetItem)
	if !ok {
		return m, nil
	}

	m.selectedPreset = &i.preset
	m.step = StepSummary
	return m, nil
}

// startGeneration begins the project generation process
func (m Model) startGeneration() (tea.Model, tea.Cmd) {
	m.step = StepGeneration
	m.generationDone = false
	m.currentGenStep = 0

	// Initialize generation steps
	m.generationSteps = []GenerationStep{
		{Name: "Creating project structure", Done: false},
		{Name: "Initializing Go module", Done: false},
		{Name: "Installing base template", Done: false},
	}

	// Add VPKG package installation steps
	if m.selectedPreset != nil && len(m.selectedPreset.Components) > 0 {
		for _, component := range m.selectedPreset.Components {
			m.generationSteps = append(m.generationSteps, GenerationStep{
				Name: fmt.Sprintf("Installing %s", component),
				Done: false,
			})
		}
	}

	// Add final steps
	m.generationSteps = append(m.generationSteps,
		GenerationStep{Name: "Generating configuration files", Done: false},
		GenerationStep{Name: "Initializing git repository", Done: false},
	)

	// Add example domain generation if preset has one
	if m.selectedPreset != nil && m.selectedPreset.ExampleDomain != "" {
		m.generationSteps = append(m.generationSteps,
			GenerationStep{Name: fmt.Sprintf("Creating example '%s' domain", m.selectedPreset.ExampleDomain), Done: false},
		)
	}

	// Start generation
	return m, tea.Batch(
		m.spinner.Tick,
		m.generateNextStep(0),
	)
}

// generateNextStep generates a command for the next generation step
func (m Model) generateNextStep(stepIndex int) tea.Cmd {
	if stepIndex >= len(m.generationSteps) {
		return func() tea.Msg {
			return GenerationCompleteMsg{Success: true}
		}
	}

	return func() tea.Msg {
		// Perform the actual generation on the first step
		if stepIndex == 0 {
			config := ProjectConfig{
				ProjectName: m.projectName,
				ModulePath:  m.modulePath,
				Version:     m.version,
				Preset:      m.selectedPreset,
			}

			err := GenerateProject(config)
			if err != nil {
				return GenerationStepMsg{
					StepIndex: stepIndex,
					Success:   false,
					Error:     err,
				}
			}
		}

		// All steps are done as part of GenerateProject
		// Just mark them as complete sequentially
		return GenerationStepMsg{
			StepIndex: stepIndex,
			Success:   true,
		}
	}
}
