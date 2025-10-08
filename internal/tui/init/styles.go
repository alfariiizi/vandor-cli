package init

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/alfariiizi/vandor-cli/internal/theme"
)

var (
	// Get theme styles
	styles = theme.GetCurrentStyles()

	// Title styles
	titleStyle = styles.Title.
			Bold(true).
			Padding(1, 0)

	// Section header styles
	sectionStyle = styles.Info.
			Bold(true).
			Padding(0, 0, 1, 0)

	// Info text styles
	infoStyle = styles.Info

	// Success styles
	successStyle = styles.Success.
			Bold(true)

	// Error styles
	errorStyle = styles.Error.
			Bold(true)

	// Help text styles
	helpStyle = styles.Help.
			Padding(1, 0, 0, 0)

	// Input label styles
	labelStyle = styles.Item.
			Bold(true)

	// Input value styles
	valueStyle = styles.SelectedItem

	// Dim text styles
	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))

	// Spinner style
	spinnerStyle = styles.Info

	// Progress checkmark style
	checkmarkStyle = successStyle.
			SetString("✓")

	// Progress spinner style
	processingStyle = infoStyle.
			SetString("○")

	// Box style for summary
	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 2)

	// Quit message style
	quitStyle = dimStyle.
			Italic(true)
)
