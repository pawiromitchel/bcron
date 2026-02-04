package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mitchel/bash-cron/internal/database"
	"github.com/mitchel/bash-cron/internal/models"
)

// View types
type viewType int

const (
	viewTaskList viewType = iota
	viewTaskForm
	viewTaskDetails
	viewHistory
)

// Messages
type tasksLoadedMsg struct {
	tasks []*models.Task
	err   error
}

type executionsLoadedMsg struct {
	executions []*models.Execution
	err        error
}

type taskSavedMsg struct {
	task *models.Task
	err  error
}

type taskDeletedMsg struct {
	id  int64
	err error
}

// Model is the main BubbleTea model
type Model struct {
	db          database.DB
	currentView viewType
	taskList    taskListModel
	taskForm    taskFormModel
	history     historyModel
	width       int
	height      int
	err         error
	detailTask  *models.Task
	quitting    bool
}

// NewModel creates a new TUI model
func NewModel(db database.DB) Model {
	return Model{
		db:          db,
		currentView: viewTaskList,
		taskList:    newTaskListModel(),
		quitting:    false,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		loadTasks(m.db),
		tea.EnterAltScreen,
	)
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.currentView == viewTaskList {
				m.quitting = true
				return m, tea.Quit
			}
		case "tab":
			// Switch views only from task list
			if m.currentView == viewTaskList {
				// For now, just stay on task list
				// Could add other views later
			}
			return m, nil
		case "esc":
			// Return to task list from other views
			if m.currentView != viewTaskList {
				m.currentView = viewTaskList
				return m, nil
			}
		}

		// Handle view-specific keys
		switch m.currentView {
		case viewTaskList:
			return m.updateTaskList(msg)
		case viewTaskForm:
			return m.updateTaskForm(msg)
		case viewTaskDetails:
			m.currentView = viewTaskList
			return m, nil
		case viewHistory:
			return m.updateHistory(msg)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Forward to child models based on current view
		switch m.currentView {
		case viewTaskList:
			m.taskList.width = msg.Width
			m.taskList.height = msg.Height
			var cmd tea.Cmd
			m.taskList, cmd = m.taskList.Update(msg)
			return m, cmd
		case viewTaskForm:
			m.taskForm.width = msg.Width
			m.taskForm.height = msg.Height
			var cmd tea.Cmd
			m.taskForm, cmd = m.taskForm.Update(msg)
			return m, cmd
		case viewHistory:
			m.history.width = msg.Width
			m.history.height = msg.Height
			var cmd tea.Cmd
			m.history, cmd = m.history.Update(msg)
			return m, cmd
		}

	case tasksLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.taskList.setTasks(msg.tasks)
		return m, nil

	case taskSavedMsg:
		if msg.err != nil {
			m.taskForm.setError(msg.err)
			return m, nil
		}
		// Return to task list and reload
		m.currentView = viewTaskList
		return m, loadTasks(m.db)

	case taskDeletedMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.taskList.removeTask(msg.id)
		return m, nil

	case executionsLoadedMsg:
		if msg.err != nil {
			m.history.err = msg.err
			return m, nil
		}
		m.history.setExecutions(msg.executions)
		return m, nil
	}

	return m, nil
}

// View renders the current view
func (m Model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	switch m.currentView {
	case viewTaskList:
		return m.taskList.View()
	case viewTaskForm:
		return m.taskForm.View()
	case viewTaskDetails:
		return taskDetailsView(m.detailTask)
	case viewHistory:
		return m.history.View()
	default:
		return "Unknown view"
	}
}

// updateTaskList handles task list specific updates
func (m Model) updateTaskList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "n":
		// Create new task
		m.taskForm = newTaskFormModel(formModeCreate, nil)
		m.currentView = viewTaskForm
		return m, m.taskForm.Init()

	case "e":
		// Edit selected task
		task := m.taskList.selectedTask()
		if task != nil {
			m.taskForm = newTaskFormModel(formModeEdit, task)
			m.currentView = viewTaskForm
			return m, m.taskForm.Init()
		}
		return m, nil

	case "d":
		// Delete selected task
		task := m.taskList.selectedTask()
		if task != nil {
			return m, deleteTask(m.db, task.ID)
		}
		return m, nil

	case "enter":
		// View task details
		task := m.taskList.selectedTask()
		if task != nil {
			m.detailTask = task
			m.currentView = viewTaskDetails
		}
		return m, nil

	case "h":
		// View history
		task := m.taskList.selectedTask()
		if task != nil {
			m.history = newHistoryModel(task)
			m.currentView = viewHistory
			return m, loadExecutions(m.db, task.ID)
		}
		return m, nil

	case "r":
		// Refresh task list
		return m, loadTasks(m.db)
	}

	// Update task list
	var cmd tea.Cmd
	m.taskList, cmd = m.taskList.Update(msg)
	return m, cmd
}

// updateTaskForm handles form specific updates
func (m Model) updateTaskForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		// Cancel and return to task list
		m.currentView = viewTaskList
		return m, nil

	case "enter":
		if m.taskForm.isSaveButton() {
			// Build and save task
			task, err := m.taskForm.buildTask()
			if err != nil {
				m.taskForm.setError(err)
				return m, nil
			}
			return m, saveTask(m.db, task, m.taskForm.mode)
		} else if m.taskForm.isCancelButton() {
			// Cancel and return to task list
			m.currentView = viewTaskList
			return m, nil
		}
	}

	// Update form
	var cmd tea.Cmd
	m.taskForm, cmd = m.taskForm.Update(msg)
	return m, cmd
}

// updateHistory handles history view specific updates
func (m Model) updateHistory(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "backspace":
		if m.history.view == historyViewList {
			// Return to task list
			m.currentView = viewTaskList
			return m, nil
		}
	}

	// Update history
	var cmd tea.Cmd
	m.history, cmd = m.history.Update(msg)
	return m, cmd
}

// Commands

// loadTasks loads all tasks from the database
func loadTasks(db database.DB) tea.Cmd {
	return func() tea.Msg {
		tasks, err := db.GetAllTasks()
		return tasksLoadedMsg{tasks: tasks, err: err}
	}
}

// loadExecutions loads executions for a specific task
func loadExecutions(db database.DB, taskID int64) tea.Cmd {
	return func() tea.Msg {
		executions, err := db.GetExecutionsByTaskID(taskID)
		return executionsLoadedMsg{executions: executions, err: err}
	}
}

// saveTask saves a task to the database
func saveTask(db database.DB, task *models.Task, mode formMode) tea.Cmd {
	return func() tea.Msg {
		var err error
		if mode == formModeCreate {
			err = db.CreateTask(task)
		} else {
			err = db.UpdateTask(task)
		}
		return taskSavedMsg{task: task, err: err}
	}
}

// deleteTask deletes a task from the database
func deleteTask(db database.DB, id int64) tea.Cmd {
	return func() tea.Msg {
		err := db.DeleteTask(id)
		return taskDeletedMsg{id: id, err: err}
	}
}

// Run starts the TUI application
func Run(db database.DB) error {
	p := tea.NewProgram(
		NewModel(db),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	_, err := p.Run()
	return err
}

// RunWithModel runs the TUI with a custom model (useful for testing)
func RunWithModel(m Model) error {
	p := tea.NewProgram(
		m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	_, err := p.Run()
	return err
}
