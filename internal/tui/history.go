package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mitchel/bash-cron/internal/models"
)

type historyView int

const (
	historyViewList historyView = iota
	historyViewLogs
)

type historyModel struct {
	table          table.Model
	executions     []*models.Execution
	task           *models.Task
	view           historyView
	selectedExec   *models.Execution
	width          int
	height         int
	err            error
	scrollOffset   int
	viewportHeight int
}

func newHistoryModel(task *models.Task) historyModel {
	columns := []table.Column{
		{Title: "ID", Width: 6},
		{Title: "Started", Width: 20},
		{Title: "Duration", Width: 12},
		{Title: "Exit Code", Width: 10},
		{Title: "Status", Width: 12},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(15),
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

	return historyModel{
		table:          t,
		task:           task,
		executions:     []*models.Execution{},
		view:           historyViewList,
		viewportHeight: 20,
	}
}

func (m historyModel) Init() tea.Cmd {
	return nil
}

func (m historyModel) Update(msg tea.Msg) (historyModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.view == historyViewLogs {
			switch msg.String() {
			case "esc", "q", "backspace":
				m.view = historyViewList
				return m, nil
			case "up", "k":
				if m.scrollOffset > 0 {
					m.scrollOffset--
				}
				return m, nil
			case "down", "j":
				// Bound check for scroll down
				m.scrollOffset++
				m.boundScrollOffset()
				return m, nil
			case "pageup":
				m.scrollOffset -= m.viewportHeight
				if m.scrollOffset < 0 {
					m.scrollOffset = 0
				}
				return m, nil
			case "pagedown":
				m.scrollOffset += m.viewportHeight
				m.boundScrollOffset()
				return m, nil
			case "home":
				m.scrollOffset = 0
				return m, nil
			case "end":
				// Jump to end of logs
				if m.selectedExec != nil {
					m.scrollOffset = m.getMaxScrollOffset()
				}
				return m, nil
			}
		} else {
			switch msg.String() {
			case "enter":
				// View logs for selected execution
				m.selectedExec = m.getSelectedExecution()
				if m.selectedExec != nil {
					m.view = historyViewLogs
					m.scrollOffset = 0
				}
				return m, nil
			case "esc", "q", "backspace":
				// Back to task list - handled by parent
				return m, nil
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.viewportHeight = msg.Height - 15
		m.table.SetHeight(msg.Height - 10)
	}

	if m.view == historyViewList {
		m.table, cmd = m.table.Update(msg)
	}

	return m, cmd
}

func (m historyModel) View() string {
	if m.view == historyViewLogs {
		return m.renderLogsView()
	}
	return m.renderListView()
}

func (m historyModel) renderListView() string {
	var b strings.Builder

	// Title
	title := "Execution History"
	if m.task != nil {
		title = fmt.Sprintf("Execution History - %s", m.task.Name)
	}
	b.WriteString(RenderTitle(title))
	b.WriteString("\n\n")

	// Table
	if len(m.executions) == 0 {
		b.WriteString(infoStyle.Render("No execution history available"))
		b.WriteString("\n\n")
	} else {
		b.WriteString(m.table.View())
		b.WriteString("\n\n")
	}

	// Error message if any
	if m.err != nil {
		b.WriteString(RenderError(fmt.Sprintf("Error: %v", m.err)))
		b.WriteString("\n\n")
	}

	// Help text
	help := "enter: view logs | esc/q: back to tasks"
	b.WriteString(RenderHelp(help))

	return containerStyle.Render(b.String())
}

func (m historyModel) renderLogsView() string {
	if m.selectedExec == nil {
		return containerStyle.Render(RenderError("No execution selected"))
	}

	var b strings.Builder

	// Title
	b.WriteString(RenderTitle(fmt.Sprintf("Execution Logs - ID: %d", m.selectedExec.ID)))
	b.WriteString("\n\n")

	// Execution info
	info := m.formatExecutionInfo(m.selectedExec)
	b.WriteString(infoStyle.Render(info))
	b.WriteString("\n\n")

	// Logs
	logs := m.renderLogs(m.selectedExec)
	b.WriteString(logs)
	b.WriteString("\n\n")

	// Help text
	help := "up/down: scroll | pageup/pagedown: page | home: top | end: bottom | esc/q: back"
	b.WriteString(RenderHelp(help))

	return containerStyle.Render(b.String())
}

func (m historyModel) formatExecutionInfo(exec *models.Execution) string {
	duration := "N/A"
	if exec.Duration() > 0 {
		duration = exec.Duration().String()
	} else if exec.IsRunning() {
		duration = time.Since(exec.StartedAt).String() + " (running)"
	}

	exitCode := "N/A"
	if exec.ExitCode.Valid {
		exitCode = fmt.Sprintf("%d", exec.ExitCode.Int64)
	}

	completedAt := "N/A"
	if exec.CompletedAt.Valid {
		completedAt = exec.CompletedAt.Time.Format("2006-01-02 15:04:05")
	}

	return fmt.Sprintf(
		"Status:       %s\n"+
			"Started:      %s\n"+
			"Completed:    %s\n"+
			"Duration:     %s\n"+
			"Exit Code:    %s\n",
		FormatStatus(exec.Status),
		exec.StartedAt.Format("2006-01-02 15:04:05"),
		completedAt,
		duration,
		exitCode,
	)
}

func (m historyModel) renderLogs(exec *models.Execution) string {
	if !exec.HasOutput() {
		return infoStyle.Render("No output available")
	}

	// Split logs into lines
	var allLines []string
	var headerLines []string

	// Add STDOUT section
	if exec.Stdout.Valid && exec.Stdout.String != "" {
		headerLines = append(headerLines, RenderTitle("STDOUT:"))
		stdoutLines := strings.Split(exec.Stdout.String, "\n")
		for _, line := range stdoutLines {
			allLines = append(allLines, stdoutStyle.Render(line))
		}
	}

	// Add STDERR section
	if exec.Stderr.Valid && exec.Stderr.String != "" {
		if len(allLines) > 0 {
			allLines = append(allLines, "") // Add blank line separator
		}
		headerLines = append(headerLines, RenderTitle("STDERR:"))
		stderrLines := strings.Split(exec.Stderr.String, "\n")
		for _, line := range stderrLines {
			allLines = append(allLines, stderrStyle.Render(line))
		}
	}

	// If no lines to display
	if len(allLines) == 0 {
		return infoStyle.Render("No output available")
	}

	// Apply scrolling with proper bounds checking
	start := m.scrollOffset
	if start < 0 {
		start = 0
	}
	if start >= len(allLines) {
		start = len(allLines) - 1
		if start < 0 {
			start = 0
		}
	}

	end := start + m.viewportHeight
	if end > len(allLines) {
		end = len(allLines)
	}

	// Build visible content with headers
	var contentBuilder strings.Builder

	// Add headers
	if len(headerLines) > 0 {
		contentBuilder.WriteString(strings.Join(headerLines, "\n"))
		contentBuilder.WriteString("\n\n")
	}

	// Add visible lines
	visibleLines := allLines[start:end]
	contentBuilder.WriteString(strings.Join(visibleLines, "\n"))

	// Show scroll indicator
	if len(allLines) > m.viewportHeight {
		scrollInfo := fmt.Sprintf("\n\n[Lines %d-%d of %d]", start+1, end, len(allLines))
		contentBuilder.WriteString(RenderHelp(scrollInfo))
	}

	return logStyle.Render(contentBuilder.String())
}

func (m *historyModel) setExecutions(executions []*models.Execution) {
	m.executions = executions
	m.updateTable()
}

func (m *historyModel) updateTable() {
	rows := []table.Row{}
	for _, exec := range m.executions {
		duration := "N/A"
		if exec.Duration() > 0 {
			duration = exec.Duration().String()
		} else if exec.IsRunning() {
			duration = time.Since(exec.StartedAt).String()
		}

		exitCode := "N/A"
		if exec.ExitCode.Valid {
			exitCode = fmt.Sprintf("%d", exec.ExitCode.Int64)
		}

		rows = append(rows, table.Row{
			fmt.Sprintf("%d", exec.ID),
			exec.StartedAt.Format("2006-01-02 15:04:05"),
			duration,
			exitCode,
			exec.Status,
		})
	}
	m.table.SetRows(rows)
}

func (m *historyModel) getSelectedExecution() *models.Execution {
	if len(m.executions) == 0 {
		return nil
	}
	cursor := m.table.Cursor()
	if cursor >= 0 && cursor < len(m.executions) {
		return m.executions[cursor]
	}
	return nil
}

func (m *historyModel) setTask(task *models.Task) {
	m.task = task
}

// boundScrollOffset ensures scroll offset is within valid bounds
func (m *historyModel) boundScrollOffset() {
	if m.selectedExec == nil {
		m.scrollOffset = 0
		return
	}

	maxOffset := m.getMaxScrollOffset()
	if m.scrollOffset > maxOffset {
		m.scrollOffset = maxOffset
	}
	if m.scrollOffset < 0 {
		m.scrollOffset = 0
	}
}

// getMaxScrollOffset calculates the maximum valid scroll offset
func (m *historyModel) getMaxScrollOffset() int {
	if m.selectedExec == nil {
		return 0
	}

	totalLines := m.countLogLines(m.selectedExec)
	maxOffset := totalLines - m.viewportHeight
	if maxOffset < 0 {
		maxOffset = 0
	}
	return maxOffset
}

// countLogLines counts the total number of log lines
func (m *historyModel) countLogLines(exec *models.Execution) int {
	if exec == nil || !exec.HasOutput() {
		return 0
	}

	count := 0

	if exec.Stdout.Valid && exec.Stdout.String != "" {
		stdoutLines := strings.Split(exec.Stdout.String, "\n")
		count += len(stdoutLines)
	}

	if exec.Stderr.Valid && exec.Stderr.String != "" {
		stderrLines := strings.Split(exec.Stderr.String, "\n")
		count += len(stderrLines)
		// Add 1 for blank line separator if both stdout and stderr exist
		if exec.Stdout.Valid && exec.Stdout.String != "" {
			count++
		}
	}

	return count
}
