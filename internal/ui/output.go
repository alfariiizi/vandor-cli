package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// OutputFormat represents the output format
type OutputFormat string

const (
	FormatPlain OutputFormat = "plain"
	FormatJSON  OutputFormat = "json"
	FormatTable OutputFormat = "table"
)

// VerbosityLevel represents the output verbosity level
type VerbosityLevel int

const (
	VerbosityQuiet VerbosityLevel = iota
	VerbosityNormal
	VerbosityVerbose
	VerbosityDebug
)

// Output handles formatted output
type Output struct {
	writer    io.Writer
	verbosity VerbosityLevel
	format    OutputFormat
}

// NewOutput creates a new output handler
func NewOutput() *Output {
	return &Output{
		writer:    os.Stdout,
		verbosity: VerbosityNormal,
		format:    FormatPlain,
	}
}

// SetWriter sets the output writer
func (o *Output) SetWriter(w io.Writer) {
	o.writer = w
}

// SetVerbosity sets the verbosity level
func (o *Output) SetVerbosity(level VerbosityLevel) {
	o.verbosity = level
}

// SetFormat sets the output format
func (o *Output) SetFormat(format OutputFormat) {
	o.format = format
}

// IsQuiet returns true if in quiet mode
func (o *Output) IsQuiet() bool {
	return o.verbosity == VerbosityQuiet
}

// IsVerbose returns true if in verbose mode
func (o *Output) IsVerbose() bool {
	return o.verbosity >= VerbosityVerbose
}

// IsDebug returns true if in debug mode
func (o *Output) IsDebug() bool {
	return o.verbosity >= VerbosityDebug
}

// Print outputs a message (respects verbosity)
func (o *Output) Print(message string) {
	if o.verbosity >= VerbosityNormal {
		fmt.Fprintln(o.writer, message)
	}
}

// Printf outputs a formatted message (respects verbosity)
func (o *Output) Printf(format string, args ...interface{}) {
	if o.verbosity >= VerbosityNormal {
		fmt.Fprintf(o.writer, format+"\n", args...)
	}
}

// Verbose outputs a verbose message
func (o *Output) Verbose(message string) {
	if o.verbosity >= VerbosityVerbose {
		fmt.Fprintf(o.writer, "[VERBOSE] %s\n", message)
	}
}

// Verbosef outputs a formatted verbose message
func (o *Output) Verbosef(format string, args ...interface{}) {
	if o.verbosity >= VerbosityVerbose {
		fmt.Fprintf(o.writer, "[VERBOSE] "+format+"\n", args...)
	}
}

// Debug outputs a debug message
func (o *Output) Debug(message string) {
	if o.verbosity >= VerbosityDebug {
		fmt.Fprintf(o.writer, "[DEBUG] %s\n", message)
	}
}

// Debugf outputs a formatted debug message
func (o *Output) Debugf(format string, args ...interface{}) {
	if o.verbosity >= VerbosityDebug {
		fmt.Fprintf(o.writer, "[DEBUG] "+format+"\n", args...)
	}
}

// Success outputs a success message
func (o *Output) Success(message string) {
	if o.verbosity >= VerbosityNormal {
		fmt.Fprintf(o.writer, "✓ %s\n", message)
	}
}

// Info outputs an info message
func (o *Output) Info(message string) {
	if o.verbosity >= VerbosityNormal {
		fmt.Fprintf(o.writer, "ℹ %s\n", message)
	}
}

// Warning outputs a warning message
func (o *Output) Warning(message string) {
	if o.verbosity >= VerbosityNormal {
		fmt.Fprintf(o.writer, "⚠ %s\n", message)
	}
}

// Error outputs an error message (always shown, even in quiet mode)
func (o *Output) Error(message string) {
	fmt.Fprintf(o.writer, "✗ %s\n", message)
}

// Table outputs data as a table
type Table struct {
	headers []string
	rows    [][]string
	writer  io.Writer
}

// NewTable creates a new table
func NewTable(headers []string) *Table {
	return &Table{
		headers: headers,
		rows:    make([][]string, 0),
		writer:  os.Stdout,
	}
}

// SetWriter sets the output writer
func (t *Table) SetWriter(w io.Writer) {
	t.writer = w
}

// AddRow adds a row to the table
func (t *Table) AddRow(row []string) {
	t.rows = append(t.rows, row)
}

// Render renders the table
func (t *Table) Render() {
	if len(t.headers) == 0 {
		return
	}

	// Calculate column widths
	widths := make([]int, len(t.headers))
	for i, header := range t.headers {
		widths[i] = len(header)
	}

	for _, row := range t.rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Print header
	t.printSeparator(widths)
	t.printRow(t.headers, widths)
	t.printSeparator(widths)

	// Print rows
	for _, row := range t.rows {
		t.printRow(row, widths)
	}
	t.printSeparator(widths)
}

func (t *Table) printSeparator(widths []int) {
	parts := make([]string, len(widths))
	for i, width := range widths {
		parts[i] = strings.Repeat("-", width+2)
	}
	fmt.Fprintf(t.writer, "+%s+\n", strings.Join(parts, "+"))
}

func (t *Table) printRow(row []string, widths []int) {
	parts := make([]string, len(widths))
	for i, width := range widths {
		cell := ""
		if i < len(row) {
			cell = row[i]
		}
		parts[i] = fmt.Sprintf(" %-*s ", width, cell)
	}
	fmt.Fprintf(t.writer, "|%s|\n", strings.Join(parts, "|"))
}

// JSONOutput outputs data as JSON
func (o *Output) JSONOutput(data interface{}) error {
	encoder := json.NewEncoder(o.writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// List outputs a bulleted list
func (o *Output) List(items []string) {
	if o.verbosity >= VerbosityNormal {
		for _, item := range items {
			fmt.Fprintf(o.writer, "  • %s\n", item)
		}
	}
}

// NumberedList outputs a numbered list
func (o *Output) NumberedList(items []string) {
	if o.verbosity >= VerbosityNormal {
		for i, item := range items {
			fmt.Fprintf(o.writer, "  %d. %s\n", i+1, item)
		}
	}
}

// Section outputs a section header
func (o *Output) Section(title string) {
	if o.verbosity >= VerbosityNormal {
		fmt.Fprintf(o.writer, "\n%s\n%s\n", title, strings.Repeat("=", len(title)))
	}
}

// Subsection outputs a subsection header
func (o *Output) Subsection(title string) {
	if o.verbosity >= VerbosityNormal {
		fmt.Fprintf(o.writer, "\n%s\n%s\n", title, strings.Repeat("-", len(title)))
	}
}
