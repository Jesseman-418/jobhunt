package ui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/Jesseman-418/jobhunt/internal/models"
)

var (
	// Title is the style used for section headers.
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7C3AED")).
		MarginBottom(1)

	// Subtitle is a secondary header style.
	Subtitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#A78BFA"))

	// Success indicates a positive result.
	Success = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#10B981"))

	// Warning indicates something to pay attention to.
	Warning = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F59E0B"))

	// Error indicates a problem.
	Error = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#EF4444"))

	// Muted is for secondary information.
	Muted = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280"))

	// Highlight calls attention to a value.
	Highlight = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#3B82F6"))

	// StatusBox renders a bordered box around the stats dashboard.
	StatusBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7C3AED")).
			Padding(1, 2).
			MarginTop(1)
)

// StatusColor returns the appropriate color for a given job status.
func StatusColor(status models.Status) lipgloss.Color {
	switch status {
	case models.StatusSaved:
		return lipgloss.Color("#6B7280") // gray
	case models.StatusApplied:
		return lipgloss.Color("#3B82F6") // blue
	case models.StatusScreening:
		return lipgloss.Color("#8B5CF6") // purple
	case models.StatusInterview:
		return lipgloss.Color("#F59E0B") // amber
	case models.StatusOffer:
		return lipgloss.Color("#10B981") // green
	case models.StatusRejected:
		return lipgloss.Color("#EF4444") // red
	case models.StatusWithdrawn:
		return lipgloss.Color("#9CA3AF") // light gray
	default:
		return lipgloss.Color("#FFFFFF")
	}
}

// StyledStatus returns the status string rendered in its assigned color.
func StyledStatus(status models.Status) string {
	return lipgloss.NewStyle().
		Foreground(StatusColor(status)).
		Bold(true).
		Render(string(status))
}
