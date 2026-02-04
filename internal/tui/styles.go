package tui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors
	colorGreen  = lipgloss.Color("#00ff00")
	colorRed    = lipgloss.Color("#ff0000")
	colorYellow = lipgloss.Color("#ffff00")
	colorBlue   = lipgloss.Color("#00bfff")
	colorGray   = lipgloss.Color("#808080")
	colorWhite  = lipgloss.Color("#ffffff")
	colorPurple = lipgloss.Color("#9370db")

	// Base styles
	baseStyle = lipgloss.NewStyle().
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPurple)

	// Title style
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPurple).
			Padding(0, 1)

	// Status styles
	statusCompletedStyle = lipgloss.NewStyle().
				Foreground(colorGreen).
				Bold(true)

	statusFailedStyle = lipgloss.NewStyle().
				Foreground(colorRed).
				Bold(true)

	statusPendingStyle = lipgloss.NewStyle().
				Foreground(colorYellow).
				Bold(true)

	statusRunningStyle = lipgloss.NewStyle().
				Foreground(colorBlue).
				Bold(true)

	statusCancelledStyle = lipgloss.NewStyle().
				Foreground(colorGray).
				Bold(true)

	// Help style
	helpStyle = lipgloss.NewStyle().
			Foreground(colorGray).
			Padding(1, 0)

	// Highlight style for selected items
	selectedStyle = lipgloss.NewStyle().
			Foreground(colorPurple).
			Bold(true)

	// Form styles
	inputLabelStyle = lipgloss.NewStyle().
			Foreground(colorWhite).
			Bold(true).
			Width(20)

	inputStyle = lipgloss.NewStyle().
			Foreground(colorWhite).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorGray).
			Padding(0, 1)

	focusedInputStyle = lipgloss.NewStyle().
				Foreground(colorWhite).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorPurple).
				Padding(0, 1)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(colorGreen).
			Bold(true)

	// Button styles
	buttonStyle = lipgloss.NewStyle().
			Foreground(colorWhite).
			Background(colorPurple).
			Padding(0, 2).
			MarginRight(2)

	activeButtonStyle = lipgloss.NewStyle().
				Foreground(colorPurple).
				Background(colorWhite).
				Padding(0, 2).
				MarginRight(2).
				Bold(true)

	// Table styles
	tableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorPurple).
				BorderStyle(lipgloss.NormalBorder()).
				BorderBottom(true).
				BorderForeground(colorPurple)

	tableCellStyle = lipgloss.NewStyle().
			Padding(0, 1)

	selectedRowStyle = lipgloss.NewStyle().
				Background(colorPurple).
				Foreground(colorWhite).
				Bold(true)

	// Log viewer styles
	logStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorGray).
			Padding(1).
			Width(80)

	stdoutStyle = lipgloss.NewStyle().
			Foreground(colorGreen)

	stderrStyle = lipgloss.NewStyle().
			Foreground(colorRed)

	// Info box style
	infoStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBlue).
			Padding(1, 2)

	// Container styles
	containerStyle = lipgloss.NewStyle().
			Padding(1, 2)

	// Divider style
	dividerStyle = lipgloss.NewStyle().
			Foreground(colorGray).
			Padding(0, 1)
)

// GetStatusStyle returns the appropriate style for a given status
func GetStatusStyle(status string) lipgloss.Style {
	switch status {
	case "completed", "success":
		return statusCompletedStyle
	case "failed":
		return statusFailedStyle
	case "pending":
		return statusPendingStyle
	case "running":
		return statusRunningStyle
	case "cancelled":
		return statusCancelledStyle
	default:
		return lipgloss.NewStyle()
	}
}

// FormatStatus formats a status string with the appropriate style
func FormatStatus(status string) string {
	return GetStatusStyle(status).Render(status)
}

// RenderTitle renders a title with the title style
func RenderTitle(title string) string {
	return titleStyle.Render(title)
}

// RenderHelp renders help text with the help style
func RenderHelp(text string) string {
	return helpStyle.Render(text)
}

// RenderError renders error text with the error style
func RenderError(text string) string {
	return errorStyle.Render(text)
}

// RenderSuccess renders success text with the success style
func RenderSuccess(text string) string {
	return successStyle.Render(text)
}

// RenderButton renders a button with the appropriate style
func RenderButton(text string, active bool) string {
	if active {
		return activeButtonStyle.Render(text)
	}
	return buttonStyle.Render(text)
}

// RenderDivider renders a divider line
func RenderDivider() string {
	return dividerStyle.Render("───────────────────────────────────────────────────────────────────────────────")
}
