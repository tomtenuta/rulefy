package handler

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/fatih/color"
)

// ProgressReporter reports progress to console
type ProgressReporter interface {
	Start(stage string)
	Update(message string)
	Complete(message string)
	Fail(err error)
	Info(message string)
	Warning(message string)
}

// ConsoleReporter implements ProgressReporter with colored output
type ConsoleReporter struct {
	writer io.Writer

	// Colors
	cyan   *color.Color
	green  *color.Color
	yellow *color.Color
	red    *color.Color
	gray   *color.Color
	blue   *color.Color

	// State
	verbose bool
}

// NewConsoleReporter creates a new console reporter
func NewConsoleReporter(verbose bool) *ConsoleReporter {
	return &ConsoleReporter{
		writer:  os.Stdout,
		cyan:    color.New(color.FgCyan, color.Bold),
		green:   color.New(color.FgGreen),
		yellow:  color.New(color.FgYellow),
		red:     color.New(color.FgRed, color.Bold),
		gray:    color.New(color.FgHiBlack),
		blue:    color.New(color.FgBlue),
		verbose: verbose,
	}
}

// Start begins a new stage
func (r *ConsoleReporter) Start(stage string) {
	r.cyan.Fprintf(r.writer, "\n%s\n", stage)
}

// Update shows progress update
func (r *ConsoleReporter) Update(message string) {
	if r.verbose {
		r.gray.Fprintf(r.writer, "  ⏳ %s\n", message)
	}
}

// Complete shows successful completion
func (r *ConsoleReporter) Complete(message string) {
	r.green.Fprintf(r.writer, "  ✓ %s\n", message)
}

// Fail shows failure
func (r *ConsoleReporter) Fail(err error) {
	r.red.Fprintf(r.writer, "  ✗ Error: %v\n", err)
}

// Info shows informational message
func (r *ConsoleReporter) Info(message string) {
	r.blue.Fprintf(r.writer, "  ℹ %s\n", message)
}

// Warning shows warning message
func (r *ConsoleReporter) Warning(message string) {
	r.yellow.Fprintf(r.writer, "  ⚠ %s\n", message)
}

// FormatDuration formats duration for display
func FormatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf("%.1fm", d.Minutes())
}

// FormatTokens formats token count with K/M suffix
func FormatTokens(tokens int) string {
	if tokens < 1000 {
		return fmt.Sprintf("%d tokens", tokens)
	}
	if tokens < 1000000 {
		return fmt.Sprintf("%.1fK tokens", float64(tokens)/1000)
	}
	return fmt.Sprintf("%.1fM tokens", float64(tokens)/1000000)
}

// FormatCost formats cost in USD
func FormatCost(cost float64) string {
	if cost < 0.01 {
		return fmt.Sprintf("$%.4f", cost)
	}
	return fmt.Sprintf("$%.2f", cost)
}

// FormatFileSize formats file size with KB/MB suffix
func FormatFileSize(bytes int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)

	if bytes < KB {
		return fmt.Sprintf("%d bytes", bytes)
	}
	if bytes < MB {
		return fmt.Sprintf("%.1f KB", float64(bytes)/KB)
	}
	if bytes < GB {
		return fmt.Sprintf("%.1f MB", float64(bytes)/MB)
	}
	return fmt.Sprintf("%.1f GB", float64(bytes)/GB)
}

// FormatPercentage formats percentage
func FormatPercentage(value, total int) string {
	if total == 0 {
		return "0%"
	}
	pct := float64(value) / float64(total) * 100
	return fmt.Sprintf("%.1f%%", pct)
}

// PrintBanner prints application banner
func PrintBanner(reporter ProgressReporter, command string) {
	reporter.Start(fmt.Sprintf("🧩 Rulefy - %s", command))
}

// PrintSuccess prints success message with emoji
func PrintSuccess(reporter ProgressReporter, message string) {
	reporter.Complete(fmt.Sprintf("✓ %s", message))
}

// PrintError prints error with formatting
func PrintError(err error) {
	red := color.New(color.FgRed, color.Bold)
	red.Fprintf(os.Stderr, "\nError: %v\n", err)
}

// PrintWarning prints warning message
func PrintWarning(message string) {
	yellow := color.New(color.FgYellow)
	yellow.Fprintf(os.Stderr, "\nWarning: %s\n", message)
}
