package init

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// WizardStep represents the current step in the init wizard
type WizardStep int

const (
	StepProjectInfo WizardStep = iota
	StepPresetSelection
	StepSummary
	StepGeneration
	StepComplete
)

// Preset represents a project preset configuration
type Preset struct {
	Name         string
	DisplayName  string
	Description  string
	Architecture string   // hexagonal, eda, clean, minimal
	Components   []string // VPKG packages to install
	ExampleDomain string   // Example domain name (empty = no example)
}

// Model represents the init wizard state
type Model struct {
	// Wizard state
	step     WizardStep
	quitting bool
	err      error

	// User inputs
	projectName string
	modulePath  string
	version     string

	// Selected preset
	selectedPreset *Preset

	// UI components
	list         list.Model
	textInput    textinput.Model
	spinner      spinner.Model
	currentInput int // 0=projectName, 1=modulePath, 2=version

	// Generation state
	generationSteps []GenerationStep
	currentGenStep  int
	generationDone  bool

	// Width for responsive layout
	width int
}

// GenerationStep represents a single step in the project generation process
type GenerationStep struct {
	Name     string
	Done     bool
	Error    error
}

// GenerationCompleteMsg is sent when project generation is complete
type GenerationCompleteMsg struct {
	Success bool
	Error   error
}

// GenerationStepMsg is sent when a generation step completes
type GenerationStepMsg struct {
	StepIndex int
	Success   bool
	Error     error
}

// NewModel creates a new init wizard model
func NewModel() Model {
	// Initialize text input for project info
	ti := textinput.New()
	ti.Placeholder = "my-awesome-project"
	ti.Focus()
	ti.CharLimit = 100
	ti.Width = 50

	// Initialize spinner for generation progress
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinnerStyle

	// Initialize with empty list (will be set in Init)
	_ = list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)

	return Model{
		step:         StepProjectInfo,
		textInput:    ti,
		spinner:      s,
		currentInput: 0,
		version:      "0.1.0", // Default version
		width:        80,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		if m.width < 40 {
			m.width = 40
		}
		if m.width > 120 {
			m.width = 120
		}
		m.list.SetWidth(m.width)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			// Only allow quit on certain steps
			if m.step != StepGeneration {
				m.quitting = true
				return m, tea.Quit
			}
		case "esc":
			// Allow back navigation
			return m.handleBack()
		case "enter":
			return m.handleEnter()
		}

	case GenerationStepMsg:
		if msg.StepIndex < len(m.generationSteps) {
			m.generationSteps[msg.StepIndex].Done = msg.Success
			m.generationSteps[msg.StepIndex].Error = msg.Error
			m.currentGenStep = msg.StepIndex + 1
		}

		// If all steps done or error, mark generation as complete
		if msg.StepIndex >= len(m.generationSteps)-1 || msg.Error != nil {
			m.generationDone = true
			m.step = StepComplete
			return m, nil
		}

		// Continue with next step
		return m, m.generateNextStep(msg.StepIndex + 1)

	case GenerationCompleteMsg:
		m.generationDone = true
		m.step = StepComplete
		if msg.Error != nil {
			m.err = msg.Error
		}
		return m, nil

	case spinner.TickMsg:
		if m.step == StepGeneration && !m.generationDone {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
	}

	// Delegate to step-specific handlers
	return m.updateStep(msg)
}

// View renders the wizard UI
func (m Model) View() string {
	if m.quitting {
		return quitStyle.Render("Goodbye! 👋")
	}

	switch m.step {
	case StepProjectInfo:
		return m.renderProjectInfo()
	case StepPresetSelection:
		return m.renderPresetSelection()
	case StepSummary:
		return m.renderSummary()
	case StepGeneration:
		return m.renderGeneration()
	case StepComplete:
		return m.renderComplete()
	default:
		return "Unknown step"
	}
}
