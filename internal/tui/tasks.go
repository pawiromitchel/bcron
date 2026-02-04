package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mitchel/bash-cron/internal/models"
)

type taskListModel struct {
	table        table.Model
	tasks        []*models.Task
	filterStatus string // "all", "pending", "completed", "failed", "running"
	width        int
	height       int
	err          error
}

func newTaskListModel() taskListModel {
	columns := []table.Column{
		{Title: "ID", Width: 6},
		{Title: "Name", Width: 20},
		{Title: "Command", Width: 30},
		{Title: "Scheduled", Width: 20},
		{Title: "Status", Width: 12},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(10), // Reduced from 15 to make room for details panel
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#9370db")).
		BorderBottom(true).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#ffffff")).
		Background(lipgloss.Color("#9370db")).
		Bold(true)
	t.SetStyles(s)

	return taskListModel{
		table:        t,
		tasks:        []*models.Task{},
		filterStatus: "all",
	}
}

func (m taskListModel) Init() tea.Cmd {
	return nil
}

func (m taskListModel) Update(msg tea.Msg) (taskListModel, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "n":
			// New task - handled by parent
			return m, nil
		case "e":
			// Edit task - handled by parent
			return m, nil
		case "d":
			// Delete task - handled by parent
			return m, nil
		case "enter":
			// View details - handled by parent
			return m, nil
		case "h":
			// View history - handled by parent
			return m, nil
		case "f":
			// Cycle through filters
			m.cycleFilter()
			return m, nil
		case "r":
			// Refresh - handled by parent
			return m, nil
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Reserve space for: title(3) + table + details panel(8) + help(3) = ~14 overhead
		// Allocate roughly 60% to table, rest to details
		tableHeight := (msg.Height - 14) * 6 / 10
		if tableHeight < 5 {
			tableHeight = 5
		}
		m.table.SetHeight(tableHeight)
	}

	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m taskListModel) View() string {
	var b strings.Builder

	// Title with filter indicator
	title := "Task List"
	if m.filterStatus != "all" {
		title = fmt.Sprintf("Task List (Filter: %s)", m.filterStatus)
	}
	b.WriteString(RenderTitle(title))
	b.WriteString("\n\n")

	// Show message if no tasks match the filter
	visibleCount := m.visibleTaskCount()
	if len(m.tasks) > 0 && visibleCount == 0 {
		b.WriteString(RenderHelp(fmt.Sprintf("No tasks with status '%s'. Press 'f' to cycle filters.", m.filterStatus)))
		b.WriteString("\n\n")
	} else if len(m.tasks) == 0 {
		b.WriteString(RenderHelp("No tasks yet. Press 'n' to create a new task."))
		b.WriteString("\n\n")
	}

	// Table
	b.WriteString(m.table.View())
	b.WriteString("\n\n")

	// Error message if any
	if m.err != nil {
		b.WriteString(RenderError(fmt.Sprintf("Error: %v", m.err)))
		b.WriteString("\n\n")
	}

	// Details panel for selected task
	selectedTask := m.selectedTask()
	if selectedTask != nil && visibleCount > 0 {
		b.WriteString(m.renderDetailsPanel(selectedTask))
		b.WriteString("\n\n")
	}

	// Help text
	help := "n: new task | e: edit | d: delete | enter: full details | h: history | f: filter | r: refresh | tab: switch view | q: quit"
	b.WriteString(RenderHelp(help))

	return containerStyle.Render(b.String())
}

// renderDetailsPanel renders a compact details panel for the selected task
func (m taskListModel) renderDetailsPanel(task *models.Task) string {
	if task == nil {
		return ""
	}

	// Wrap command if it's too long (reduce width for better fit)
	command := task.Command
	maxWidth := m.width - 25 // Account for padding and borders
	if maxWidth > 100 {
		maxWidth = 100
	}
	if maxWidth < 40 {
		maxWidth = 40
	}

	wrappedCommand := wrapTextCompact(command, maxWidth)

	// Create compact details - single line summary
	detailsContent := fmt.Sprintf(
		"%s %d  •  %s %s  •  %s %s\n"+
			"%s %s\n"+
			"%s %s",
		lipgloss.NewStyle().Bold(true).Render("ID:"),
		task.ID,
		lipgloss.NewStyle().Bold(true).Render("Status:"),
		FormatStatus(task.Status),
		lipgloss.NewStyle().Bold(true).Render("Scheduled:"),
		task.ScheduledTime,
		lipgloss.NewStyle().Bold(true).Render("Command:"),
		wrappedCommand,
		lipgloss.NewStyle().Bold(true).Render("Created:"),
		task.CreatedAt.Format("2006-01-02 15:04"),
	)

	// Style the details panel with minimal padding
	detailsPanel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#9370db")).
		Padding(0, 1).
		Render(detailsContent)

	return detailsPanel
}

// wrapTextCompact wraps text more compactly without large indentation
func wrapTextCompact(text string, maxWidth int) string {
	if len(text) <= maxWidth {
		return text
	}

	var lines []string
	words := strings.Fields(text)
	currentLine := ""

	for _, word := range words {
		testLine := currentLine
		if testLine != "" {
			testLine += " "
		}
		testLine += word

		if len(testLine) > maxWidth && currentLine != "" {
			lines = append(lines, currentLine)
			currentLine = word
		} else {
			currentLine = testLine
		}
	}

	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	return strings.Join(lines, "\n           ") // Small indent for wrapped lines
}

func (m *taskListModel) setTasks(tasks []*models.Task) {
	m.tasks = tasks
	m.updateTable()
}

func (m *taskListModel) updateTable() {
	rows := []table.Row{}
	for _, task := range m.tasks {
		// Apply filter
		if m.filterStatus != "all" && task.Status != m.filterStatus {
			continue
		}

		// Truncate command if too long
		command := task.Command
		if len(command) > 30 {
			command = command[:27] + "..."
		}

		// Format scheduled time in task's timezone
		scheduledTime := task.ScheduledTime
		if timeInZone, err := task.GetScheduledTimeInZone(); err == nil {
			scheduledTime = timeInZone.Format("2006-01-02 15:04 MST")
		} else {
			// If parsing fails, just show the raw string (truncated)
			if len(scheduledTime) > 16 {
				scheduledTime = scheduledTime[:16]
			}
		}

		rows = append(rows, table.Row{
			fmt.Sprintf("%d", task.ID),
			task.Name,
			command,
			scheduledTime,
			task.Status,
		})
	}
	m.table.SetRows(rows)

	// Reset cursor if out of bounds after filtering
	if len(rows) > 0 && m.table.Cursor() >= len(rows) {
		m.table.SetCursor(0)
	}
}

func (m *taskListModel) cycleFilter() {
	filters := []string{"all", "pending", "running", "completed", "failed"}
	for i, f := range filters {
		if f == m.filterStatus {
			m.filterStatus = filters[(i+1)%len(filters)]
			// Reset cursor to beginning when filter changes
			m.table.SetCursor(0)
			m.updateTable()
			return
		}
	}
	// If we get here, the current filter wasn't found (shouldn't happen)
	// Reset to "all" as a safety measure
	m.filterStatus = "all"
	m.table.SetCursor(0)
	m.updateTable()
}

func (m *taskListModel) selectedTask() *models.Task {
	if len(m.tasks) == 0 {
		return nil
	}

	cursor := m.table.Cursor()

	// Bounds check: cursor should never be negative
	if cursor < 0 {
		return nil
	}

	// Find the task at the cursor position considering the filter
	visibleIndex := 0
	for _, task := range m.tasks {
		if m.filterStatus != "all" && task.Status != m.filterStatus {
			continue
		}
		if visibleIndex == cursor {
			return task
		}
		visibleIndex++
	}

	// If we get here, cursor was out of bounds for visible tasks
	return nil
}

func (m *taskListModel) selectedTaskID() int64 {
	task := m.selectedTask()
	if task == nil {
		return -1
	}
	return task.ID
}

func (m *taskListModel) removeTask(id int64) {
	// Get current cursor position before removal
	cursor := m.table.Cursor()

	newTasks := []*models.Task{}
	for _, task := range m.tasks {
		if task.ID != id {
			newTasks = append(newTasks, task)
		}
	}
	m.tasks = newTasks
	m.updateTable()

	// Adjust cursor if needed after removal
	visibleCount := m.visibleTaskCount()
	if visibleCount > 0 && cursor >= visibleCount {
		// Move cursor to the last item if it was past the end
		m.table.SetCursor(visibleCount - 1)
	} else if visibleCount == 0 {
		// No tasks left, cursor at 0
		m.table.SetCursor(0)
	}
}

func (m *taskListModel) updateTask(updatedTask *models.Task) {
	for i, task := range m.tasks {
		if task.ID == updatedTask.ID {
			m.tasks[i] = updatedTask
			m.updateTable()
			return
		}
	}
}

func (m *taskListModel) addTask(task *models.Task) {
	m.tasks = append([]*models.Task{task}, m.tasks...)
	m.updateTable()
}

// visibleTaskCount returns the number of tasks visible with the current filter
func (m *taskListModel) visibleTaskCount() int {
	if m.filterStatus == "all" {
		return len(m.tasks)
	}

	count := 0
	for _, task := range m.tasks {
		if task.Status == m.filterStatus {
			count++
		}
	}
	return count
}

// taskDetailsView renders detailed information about a task
func taskDetailsView(task *models.Task) string {
	if task == nil {
		return RenderError("No task selected")
	}

	var b strings.Builder

	b.WriteString(RenderTitle("Task Details"))
	b.WriteString("\n\n")

	// Wrap command if it's too long
	command := task.Command
	const maxWidth = 100
	wrappedCommand := wrapText(command, maxWidth)

	// Task information with wrapped command
	b.WriteString(lipgloss.NewStyle().Bold(true).Render("ID:"))
	b.WriteString(fmt.Sprintf("             %d\n", task.ID))

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Name:"))
	b.WriteString(fmt.Sprintf("           %s\n", task.Name))

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Command:"))
	b.WriteString(fmt.Sprintf("        %s\n", wrappedCommand))

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Status:"))
	b.WriteString(fmt.Sprintf("         %s\n", FormatStatus(task.Status)))

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Timezone:"))
	b.WriteString(fmt.Sprintf("       %s\n", task.Timezone))

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Scheduled:"))
	b.WriteString(fmt.Sprintf("      %s\n", task.ScheduledTime))

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Created:"))
	b.WriteString(fmt.Sprintf("        %s\n", task.CreatedAt.Format("2006-01-02 15:04:05")))

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Updated:"))
	b.WriteString(fmt.Sprintf("        %s\n", task.UpdatedAt.Format("2006-01-02 15:04:05")))

	b.WriteString("\n")
	b.WriteString(RenderHelp("Press any key to return"))

	return containerStyle.Render(b.String())
}

// wrapText wraps text to a maximum width, breaking on spaces
func wrapText(text string, maxWidth int) string {
	if len(text) <= maxWidth {
		return text
	}

	var lines []string
	words := strings.Fields(text)
	currentLine := ""

	for _, word := range words {
		// If adding this word would exceed maxWidth, start a new line
		if len(currentLine)+len(word)+1 > maxWidth {
			if currentLine != "" {
				lines = append(lines, currentLine)
				currentLine = strings.Repeat(" ", 16) + word // Indent continuation lines
			} else {
				// Word itself is longer than maxWidth, just add it
				lines = append(lines, word)
			}
		} else {
			if currentLine == "" {
				currentLine = word
			} else {
				currentLine += " " + word
			}
		}
	}

	// Add the last line
	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	return strings.Join(lines, "\n")
}
