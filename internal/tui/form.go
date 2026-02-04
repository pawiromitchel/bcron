package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mitchel/bash-cron/internal/models"
)

type formMode int

const (
	formModeCreate formMode = iota
	formModeEdit
)

type formField int

const (
	fieldName formField = iota
	fieldCommand
	fieldDate
	fieldTime
	fieldTimezone
	fieldButtonSave
	fieldButtonCancel
)

type taskFormModel struct {
	mode         formMode
	task         *models.Task
	inputs       []textinput.Model
	focusIndex   int
	err          error
	errorField   formField // Which field has the error
	width        int
	height       int
}

func newTaskFormModel(mode formMode, task *models.Task) taskFormModel {
	m := taskFormModel{
		mode:   mode,
		task:   task,
		inputs: make([]textinput.Model, 5),
	}

	// Name input
	m.inputs[fieldName] = textinput.New()
	m.inputs[fieldName].Placeholder = "task name"
	m.inputs[fieldName].Focus()
	m.inputs[fieldName].CharLimit = 100
	m.inputs[fieldName].Width = 65

	// Command input
	m.inputs[fieldCommand] = textinput.New()
	m.inputs[fieldCommand].Placeholder = "bash command to execute"
	m.inputs[fieldCommand].CharLimit = 500
	m.inputs[fieldCommand].Width = 65

	// Date input
	m.inputs[fieldDate] = textinput.New()
	m.inputs[fieldDate].Placeholder = "YYYY-MM-DD (e.g., 2026-02-05)"
	m.inputs[fieldDate].CharLimit = 10
	m.inputs[fieldDate].Width = 65

	// Time input
	m.inputs[fieldTime] = textinput.New()
	m.inputs[fieldTime].Placeholder = "HH:MM (24-hour, e.g., 14:30)"
	m.inputs[fieldTime].CharLimit = 5
	m.inputs[fieldTime].Width = 65

	// Timezone input
	m.inputs[fieldTimezone] = textinput.New()
	m.inputs[fieldTimezone].Placeholder = "UTC, America/New_York, etc."
	m.inputs[fieldTimezone].CharLimit = 50
	m.inputs[fieldTimezone].Width = 65

	// If editing, populate fields
	if mode == formModeEdit && task != nil {
		m.inputs[fieldName].SetValue(task.Name)
		m.inputs[fieldCommand].SetValue(task.Command)
		m.inputs[fieldTimezone].SetValue(task.Timezone)

		// Format date and time from the scheduled time string
		if timeInZone, err := task.GetScheduledTimeInZone(); err == nil {
			m.inputs[fieldDate].SetValue(timeInZone.Format("2006-01-02"))
			m.inputs[fieldTime].SetValue(timeInZone.Format("15:04"))
		} else {
			// If we can't parse, just try to extract from the string
			// Assume format like "2006-01-02 15:04:05"
			parts := strings.Fields(task.ScheduledTime)
			if len(parts) >= 2 && len(parts[1]) >= 5 {
				m.inputs[fieldDate].SetValue(parts[0])
				m.inputs[fieldTime].SetValue(parts[1][:5]) // Take HH:MM
			} else if len(parts) >= 1 {
				// Only date available
				m.inputs[fieldDate].SetValue(parts[0])
			}
		}
	} else {
		// Default timezone to UTC for new tasks
		m.inputs[fieldTimezone].SetValue("UTC")
	}

	return m
}

func (m taskFormModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m taskFormModel) Update(msg tea.Msg) (taskFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "tab", "shift+tab", "up", "down":
			s := msg.String()

			// Clear any previous error when navigating
			m.clearError()

			// Move focus
			if s == "up" || s == "shift+tab" {
				m.focusIndex--
			} else {
				m.focusIndex++
			}

			// Wrap around focus
			if m.focusIndex > int(fieldButtonCancel) {
				m.focusIndex = int(fieldName)
			} else if m.focusIndex < int(fieldName) {
				m.focusIndex = int(fieldButtonCancel)
			}

			// Update input focus (only for actual input fields, not buttons)
			for i := range m.inputs {
				if i == m.focusIndex && m.focusIndex < len(m.inputs) {
					m.inputs[i].Focus()
				} else {
					m.inputs[i].Blur()
				}
			}

			return m, nil

		case "enter":
			// If on a text input field, treat enter as tab (move to next field)
			if m.focusIndex < int(fieldButtonSave) {
				m.focusIndex++
				// Update input focus
				for i := range m.inputs {
					if i == m.focusIndex && m.focusIndex < len(m.inputs) {
						m.inputs[i].Focus()
					} else {
						m.inputs[i].Blur()
					}
				}
				return m, nil
			}
			// If on buttons, the parent will handle the action
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	// Update the focused input (only if focus is on an actual input field)
	if m.focusIndex < len(m.inputs) {
		var cmd tea.Cmd
		m.inputs[m.focusIndex], cmd = m.inputs[m.focusIndex].Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m taskFormModel) View() string {
	var b strings.Builder

	// Title
	if m.mode == formModeCreate {
		b.WriteString(RenderTitle("Create New Task"))
	} else {
		b.WriteString(RenderTitle("Edit Task"))
	}
	b.WriteString("\n\n")

	// Form fields
	fields := []struct {
		label string
		index formField
	}{
		{"Name:", fieldName},
		{"Command:", fieldCommand},
		{"Date:", fieldDate},
		{"Time:", fieldTime},
		{"Timezone:", fieldTimezone},
	}

	for _, field := range fields {
		// Label with fixed width for alignment
		label := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#ffffff")).
			Width(12).
			Render(field.label)

		input := m.inputs[field.index].View()

		// Apply styling based on focus and error state
		var styledInput string
		if m.err != nil && m.errorField == field.index {
			// Error field styling - red border
			errorInputStyle := lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ffffff")).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#ff0000")).
				Padding(0, 1).
				Width(70)
			styledInput = errorInputStyle.Render(input)
		} else if m.focusIndex == int(field.index) {
			// Focused - purple border
			focusStyle := lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ffffff")).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#9370db")).
				Padding(0, 1).
				Width(70)
			styledInput = focusStyle.Render(input)
		} else {
			// Normal - gray border
			normalStyle := lipgloss.NewStyle().
				Foreground(lipgloss.Color("#aaaaaa")).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#555555")).
				Padding(0, 1).
				Width(70)
			styledInput = normalStyle.Render(input)
		}
		b.WriteString(fmt.Sprintf("%s %s\n\n", label, styledInput))
	}

	b.WriteString("\n")

	// Buttons
	saveBtn := RenderButton("Save", m.focusIndex == int(fieldButtonSave))
	cancelBtn := RenderButton("Cancel", m.focusIndex == int(fieldButtonCancel))
	b.WriteString(saveBtn)
	b.WriteString(" ")
	b.WriteString(cancelBtn)
	b.WriteString("\n\n")

	// Error message
	if m.err != nil {
		b.WriteString(RenderError(fmt.Sprintf("⚠  %v", m.err)))
		b.WriteString("\n\n")
	}

	// Help text
	help := "↑/↓ tab/shift+tab: navigate | enter: next field/confirm | esc: cancel"
	b.WriteString(RenderHelp(help))

	return containerStyle.Render(b.String())
}

func (m *taskFormModel) validate() error {
	// Clear previous error field
	m.errorField = -1

	// Validate name
	if strings.TrimSpace(m.inputs[fieldName].Value()) == "" {
		m.errorField = fieldName
		return fmt.Errorf("name is required")
	}

	// Validate command
	if strings.TrimSpace(m.inputs[fieldCommand].Value()) == "" {
		m.errorField = fieldCommand
		return fmt.Errorf("command is required")
	}

	// Validate date
	dateStr := strings.TrimSpace(m.inputs[fieldDate].Value())
	if dateStr == "" {
		m.errorField = fieldDate
		return fmt.Errorf("date is required")
	}
	if _, err := time.Parse("2006-01-02", dateStr); err != nil {
		m.errorField = fieldDate
		return fmt.Errorf("invalid date format (use YYYY-MM-DD)")
	}

	// Validate time
	timeStr := strings.TrimSpace(m.inputs[fieldTime].Value())
	if timeStr == "" {
		m.errorField = fieldTime
		return fmt.Errorf("time is required")
	}
	if _, err := time.Parse("15:04", timeStr); err != nil {
		m.errorField = fieldTime
		return fmt.Errorf("invalid time format (use HH:MM)")
	}

	// Validate timezone
	timezone := strings.TrimSpace(m.inputs[fieldTimezone].Value())
	if timezone == "" {
		m.errorField = fieldTimezone
		return fmt.Errorf("timezone is required")
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		m.errorField = fieldTimezone
		return fmt.Errorf("invalid timezone: %v", err)
	}

	return nil
}

func (m *taskFormModel) buildTask() (*models.Task, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(m.inputs[fieldName].Value())
	command := strings.TrimSpace(m.inputs[fieldCommand].Value())
	dateStr := strings.TrimSpace(m.inputs[fieldDate].Value())
	timeStr := strings.TrimSpace(m.inputs[fieldTime].Value())
	timezone := strings.TrimSpace(m.inputs[fieldTimezone].Value())

	// Parse date and time
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, fmt.Errorf("invalid timezone: %v", err)
	}

	scheduledTime, err := time.ParseInLocation("2006-01-02 15:04", dateStr+" "+timeStr, loc)
	if err != nil {
		return nil, fmt.Errorf("invalid date/time: %v", err)
	}

	// Convert to UTC for storage and format as string
	scheduledTime = scheduledTime.UTC()
	scheduledTimeStr := scheduledTime.Format("2006-01-02 15:04:05")

	task := &models.Task{
		Name:          name,
		Command:       command,
		ScheduledTime: scheduledTimeStr,
		Timezone:      timezone,
		Status:        models.StatusPending,
	}

	// If editing, preserve the ID and timestamps
	if m.mode == formModeEdit && m.task != nil {
		task.ID = m.task.ID
		task.CreatedAt = m.task.CreatedAt
		task.UpdatedAt = time.Now()
	}

	return task, nil
}

func (m *taskFormModel) setError(err error) {
	m.err = err
	// errorField is set by validate()
}

func (m *taskFormModel) clearError() {
	m.err = nil
	m.errorField = -1
}

func (m *taskFormModel) isSaveButton() bool {
	return m.focusIndex == int(fieldButtonSave)
}

func (m *taskFormModel) isCancelButton() bool {
	return m.focusIndex == int(fieldButtonCancel)
}
