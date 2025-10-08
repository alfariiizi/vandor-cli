package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/alfariiizi/vandor-cli/internal/errors"
)

// Prompter handles interactive user prompts
type Prompter struct {
	reader io.Reader
	writer io.Writer
}

// NewPrompter creates a new prompter
func NewPrompter() *Prompter {
	return &Prompter{
		reader: os.Stdin,
		writer: os.Stdout,
	}
}

// SetReader sets the input reader
func (p *Prompter) SetReader(r io.Reader) {
	p.reader = r
}

// SetWriter sets the output writer
func (p *Prompter) SetWriter(w io.Writer) {
	p.writer = w
}

// Prompt prompts the user for input
func (p *Prompter) Prompt(message string) (string, error) {
	fmt.Fprintf(p.writer, "%s: ", message)
	scanner := bufio.NewScanner(p.reader)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", errors.Wrap(err, errors.ErrCodeInternal, "Failed to read input")
		}
		return "", errors.New(errors.ErrCodeInternal, "No input received")
	}
	return strings.TrimSpace(scanner.Text()), nil
}

// PromptWithDefault prompts with a default value
func (p *Prompter) PromptWithDefault(message, defaultValue string) (string, error) {
	fmt.Fprintf(p.writer, "%s [%s]: ", message, defaultValue)
	scanner := bufio.NewScanner(p.reader)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", errors.Wrap(err, errors.ErrCodeInternal, "Failed to read input")
		}
		return defaultValue, nil
	}
	value := strings.TrimSpace(scanner.Text())
	if value == "" {
		return defaultValue, nil
	}
	return value, nil
}

// PromptRequired prompts until a non-empty value is provided
func (p *Prompter) PromptRequired(message string) (string, error) {
	for {
		value, err := p.Prompt(message)
		if err != nil {
			return "", err
		}
		if value != "" {
			return value, nil
		}
		fmt.Fprintf(p.writer, "  ⚠ This field is required. Please provide a value.\n")
	}
}

// PromptWithValidation prompts and validates the input
func (p *Prompter) PromptWithValidation(message string, validate func(string) error) (string, error) {
	for {
		value, err := p.Prompt(message)
		if err != nil {
			return "", err
		}

		if err := validate(value); err != nil {
			if vandorErr, ok := err.(*errors.VandorError); ok {
				fmt.Fprintf(p.writer, "  ⚠ %s\n", vandorErr.Message)
				if len(vandorErr.Suggestions) > 0 {
					for _, suggestion := range vandorErr.Suggestions {
						fmt.Fprintf(p.writer, "     • %s\n", suggestion)
					}
				}
			} else {
				fmt.Fprintf(p.writer, "  ⚠ %s\n", err.Error())
			}
			continue
		}

		return value, nil
	}
}

// PromptConfirm prompts for yes/no confirmation
func (p *Prompter) PromptConfirm(message string) (bool, error) {
	fmt.Fprintf(p.writer, "%s (y/n): ", message)
	scanner := bufio.NewScanner(p.reader)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return false, errors.Wrap(err, errors.ErrCodeInternal, "Failed to read input")
		}
		return false, nil
	}

	value := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return value == "y" || value == "yes", nil
}

// PromptConfirmWithDefault prompts for confirmation with default
func (p *Prompter) PromptConfirmWithDefault(message string, defaultYes bool) (bool, error) {
	var prompt string
	if defaultYes {
		prompt = fmt.Sprintf("%s (Y/n): ", message)
	} else {
		prompt = fmt.Sprintf("%s (y/N): ", message)
	}

	fmt.Fprint(p.writer, prompt)
	scanner := bufio.NewScanner(p.reader)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return false, errors.Wrap(err, errors.ErrCodeInternal, "Failed to read input")
		}
		return defaultYes, nil
	}

	value := strings.ToLower(strings.TrimSpace(scanner.Text()))
	if value == "" {
		return defaultYes, nil
	}
	return value == "y" || value == "yes", nil
}

// PromptSelect prompts user to select from options
func (p *Prompter) PromptSelect(message string, options []string) (int, error) {
	fmt.Fprintf(p.writer, "%s\n", message)
	for i, option := range options {
		fmt.Fprintf(p.writer, "  %d) %s\n", i+1, option)
	}
	fmt.Fprintf(p.writer, "Select (1-%d): ", len(options))

	scanner := bufio.NewScanner(p.reader)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return 0, errors.Wrap(err, errors.ErrCodeInternal, "Failed to read input")
		}
		return 0, errors.New(errors.ErrCodeInvalidInput, "No selection made")
	}

	var selection int
	value := strings.TrimSpace(scanner.Text())
	if _, err := fmt.Sscanf(value, "%d", &selection); err != nil {
		return 0, errors.NewValidationError("selection", "must be a number")
	}

	if selection < 1 || selection > len(options) {
		return 0, errors.NewValidationError("selection", fmt.Sprintf("must be between 1 and %d", len(options)))
	}

	return selection - 1, nil
}

// PromptSelectWithDefault prompts user to select with a default
func (p *Prompter) PromptSelectWithDefault(message string, options []string, defaultIndex int) (int, error) {
	fmt.Fprintf(p.writer, "%s\n", message)
	for i, option := range options {
		if i == defaultIndex {
			fmt.Fprintf(p.writer, "  %d) %s [default]\n", i+1, option)
		} else {
			fmt.Fprintf(p.writer, "  %d) %s\n", i+1, option)
		}
	}
	fmt.Fprintf(p.writer, "Select (1-%d) [%d]: ", len(options), defaultIndex+1)

	scanner := bufio.NewScanner(p.reader)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return 0, errors.Wrap(err, errors.ErrCodeInternal, "Failed to read input")
		}
		return defaultIndex, nil
	}

	value := strings.TrimSpace(scanner.Text())
	if value == "" {
		return defaultIndex, nil
	}

	var selection int
	if _, err := fmt.Sscanf(value, "%d", &selection); err != nil {
		return 0, errors.NewValidationError("selection", "must be a number")
	}

	if selection < 1 || selection > len(options) {
		return 0, errors.NewValidationError("selection", fmt.Sprintf("must be between 1 and %d", len(options)))
	}

	return selection - 1, nil
}

// PromptMultiSelect prompts user to select multiple options
func (p *Prompter) PromptMultiSelect(message string, options []string) ([]int, error) {
	fmt.Fprintf(p.writer, "%s\n", message)
	for i, option := range options {
		fmt.Fprintf(p.writer, "  %d) %s\n", i+1, option)
	}
	fmt.Fprintf(p.writer, "Select multiple (comma-separated, e.g., 1,3,5): ")

	scanner := bufio.NewScanner(p.reader)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return nil, errors.Wrap(err, errors.ErrCodeInternal, "Failed to read input")
		}
		return nil, errors.New(errors.ErrCodeInvalidInput, "No selection made")
	}

	value := strings.TrimSpace(scanner.Text())
	if value == "" {
		return []int{}, nil
	}

	parts := strings.Split(value, ",")
	selections := make([]int, 0, len(parts))

	for _, part := range parts {
		var selection int
		if _, err := fmt.Sscanf(strings.TrimSpace(part), "%d", &selection); err != nil {
			return nil, errors.NewValidationError("selection", fmt.Sprintf("'%s' is not a valid number", part))
		}

		if selection < 1 || selection > len(options) {
			return nil, errors.NewValidationError("selection", fmt.Sprintf("%d is out of range (1-%d)", selection, len(options)))
		}

		selections = append(selections, selection-1)
	}

	return selections, nil
}
