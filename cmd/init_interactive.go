package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	initwizard "github.com/alfariiizi/vandor-cli/internal/tui/init"
)

// runInteractiveInit runs the interactive init wizard
func runInteractiveInit() error {
	// Create and run the Bubble Tea program
	p := tea.NewProgram(initwizard.NewModel())

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running init wizard: %w", err)
	}

	return nil
}
