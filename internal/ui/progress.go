// Package ui provides user interface components for the Vandor CLI
package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// ProgressBar represents a progress indicator
type ProgressBar struct {
	width     int
	current   int
	total     int
	prefix    string
	writer    io.Writer
	startTime time.Time
	lastDraw  time.Time
}

// NewProgressBar creates a new progress bar
func NewProgressBar(total int, prefix string) *ProgressBar {
	return &ProgressBar{
		width:     40,
		total:     total,
		prefix:    prefix,
		writer:    os.Stdout,
		startTime: time.Now(),
	}
}

// SetWriter sets the output writer
func (p *ProgressBar) SetWriter(w io.Writer) {
	p.writer = w
}

// Update increments the progress
func (p *ProgressBar) Update(n int) {
	p.current += n
	if p.current > p.total {
		p.current = p.total
	}
	p.draw()
}

// Set sets the current progress
func (p *ProgressBar) Set(n int) {
	p.current = n
	if p.current > p.total {
		p.current = p.total
	}
	p.draw()
}

// Finish completes the progress bar
func (p *ProgressBar) Finish() {
	p.current = p.total
	p.draw()
	fmt.Fprintln(p.writer)
}

// draw renders the progress bar
func (p *ProgressBar) draw() {
	// Throttle updates (max 10 updates per second)
	now := time.Now()
	if now.Sub(p.lastDraw) < 100*time.Millisecond && p.current < p.total {
		return
	}
	p.lastDraw = now

	// Calculate percentage
	percent := float64(p.current) / float64(p.total) * 100
	if percent > 100 {
		percent = 100
	}

	// Calculate filled portion
	filled := int(float64(p.width) * float64(p.current) / float64(p.total))
	if filled > p.width {
		filled = p.width
	}

	// Build bar
	bar := strings.Repeat("█", filled) + strings.Repeat("░", p.width-filled)

	// Calculate elapsed and ETA
	elapsed := time.Since(p.startTime)
	var eta string
	if p.current > 0 && p.current < p.total {
		rate := float64(p.current) / elapsed.Seconds()
		remaining := float64(p.total-p.current) / rate
		eta = fmt.Sprintf(" ETA: %s", formatDuration(time.Duration(remaining)*time.Second))
	}

	// Print progress
	fmt.Fprintf(p.writer, "\r%s [%s] %3.0f%% (%d/%d)%s",
		p.prefix, bar, percent, p.current, p.total, eta)
}

// Spinner represents a spinning progress indicator
type Spinner struct {
	frames    []string
	current   int
	message   string
	writer    io.Writer
	stopChan  chan bool
	isRunning bool
}

// NewSpinner creates a new spinner
func NewSpinner(message string) *Spinner {
	return &Spinner{
		frames:   []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		message:  message,
		writer:   os.Stdout,
		stopChan: make(chan bool),
	}
}

// SetMessage updates the spinner message
func (s *Spinner) SetMessage(message string) {
	s.message = message
}

// SetWriter sets the output writer
func (s *Spinner) SetWriter(w io.Writer) {
	s.writer = w
}

// Start begins the spinner animation
func (s *Spinner) Start() {
	if s.isRunning {
		return
	}

	s.isRunning = true
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-s.stopChan:
				return
			case <-ticker.C:
				s.current = (s.current + 1) % len(s.frames)
				fmt.Fprintf(s.writer, "\r%s %s", s.frames[s.current], s.message)
			}
		}
	}()
}

// Stop ends the spinner animation
func (s *Spinner) Stop() {
	if !s.isRunning {
		return
	}

	s.isRunning = false
	s.stopChan <- true
	fmt.Fprintf(s.writer, "\r%s\r", strings.Repeat(" ", len(s.message)+5))
}

// Success stops the spinner and shows a success message
func (s *Spinner) Success(message string) {
	s.Stop()
	fmt.Fprintf(s.writer, "✓ %s\n", message)
}

// Fail stops the spinner and shows a failure message
func (s *Spinner) Fail(message string) {
	s.Stop()
	fmt.Fprintf(s.writer, "✗ %s\n", message)
}

// StepProgress represents a multi-step progress indicator
type StepProgress struct {
	steps     []string
	current   int
	writer    io.Writer
	startTime time.Time
}

// NewStepProgress creates a new step progress indicator
func NewStepProgress(steps []string) *StepProgress {
	return &StepProgress{
		steps:     steps,
		current:   -1,
		writer:    os.Stdout,
		startTime: time.Now(),
	}
}

// SetWriter sets the output writer
func (sp *StepProgress) SetWriter(w io.Writer) {
	sp.writer = w
}

// Next moves to the next step
func (sp *StepProgress) Next() {
	sp.current++
	if sp.current < len(sp.steps) {
		fmt.Fprintf(sp.writer, "[%d/%d] %s...\n", sp.current+1, len(sp.steps), sp.steps[sp.current])
	}
}

// Success marks the current step as successful
func (sp *StepProgress) Success(message string) {
	if sp.current >= 0 && sp.current < len(sp.steps) {
		fmt.Fprintf(sp.writer, "  ✓ %s\n", message)
	}
}

// Fail marks the current step as failed
func (sp *StepProgress) Fail(message string) {
	if sp.current >= 0 && sp.current < len(sp.steps) {
		fmt.Fprintf(sp.writer, "  ✗ %s\n", message)
	}
}

// Finish completes the progress
func (sp *StepProgress) Finish() {
	elapsed := time.Since(sp.startTime)
	fmt.Fprintf(sp.writer, "\nCompleted in %s\n", formatDuration(elapsed))
}

// formatDuration formats a duration in a human-readable format
func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	if d < time.Hour {
		minutes := int(d.Minutes())
		seconds := int(d.Seconds()) % 60
		return fmt.Sprintf("%dm%ds", minutes, seconds)
	}
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	return fmt.Sprintf("%dh%dm", hours, minutes)
}
