package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/vairabarath/tdo/internal/models"
	"github.com/vairabarath/tdo/internal/storage"
	"github.com/vairabarath/tdo/internal/ui"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// Wrapper type in main package
type mainModel struct {
	models.Model
}

func (m mainModel) Init() tea.Cmd {
	return nil
}

func (m mainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle add project view
		if m.CurrentView == models.AddProjectView {
			newModel, newCmd := handleAddProjectInput(m.Model, msg)
			m.Model = newModel
			return m, newCmd
		}

		// Handle delete confirmation
		if m.CurrentView == models.DeleteProjectConfirmView {
			newModel, newCmd := handleDeleteConfirm(m.Model, msg)
			m.Model = newModel
			return m, newCmd
		}

		// Handle add todo input
		if m.InputMode {
			newModel, newCmd := handleAddTodoInput(m.Model, msg)
			m.Model = newModel
			return m, newCmd
		}

		// Handle project list view
		if m.CurrentView == models.ProjectListView {
			newModel, newCmd := handleProjectListInput(m.Model, msg)
			m.Model = newModel
			return m, newCmd
		}

		// Handle todo list view
		if m.CurrentView == models.TodoListView {
			newModel, newCmd := handleTodoListInput(m.Model, msg)
			m.Model = newModel
			return m, newCmd
		}
	}

	return m, cmd
}

func (m mainModel) View() string {
	switch m.CurrentView {
	case models.AddTodoView:
		return ui.RenderAddTodoView(m.Model)
	case models.AddProjectView:
		return ui.RenderAddProjectView(m.Model)
	case models.DeleteProjectConfirmView:
		return ui.RenderDeleteConfirmView(m.Model)
	case models.ProjectListView:
		return ui.RenderProjectListView(m.Model)
	case models.TodoListView:
		return ui.RenderTodoListView(m.Model)
	default:
		return ""
	}
}

// Input handlers
func handleAddProjectInput(m models.Model, msg tea.KeyMsg) (models.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg.String() {
	case ui.KeyEnter:
		if m.FocusedInput == 0 && m.ProjectNameInput.Value() != "" {
			m.FocusedInput = 1
			m.ProjectNameInput.Blur()
			m.ProjectDescInput.Focus()
			return m, textinput.Blink
		} else if m.FocusedInput == 1 && m.ProjectNameInput.Value() != "" {
			newID := m.NextProjectID()
			newProject := models.NewProject(newID, m.ProjectNameInput.Value(), m.ProjectDescInput.Value())
			m.Projects = append(m.Projects, *newProject)
			m.ProjectNameInput.Reset()
			m.ProjectDescInput.Reset()
			m.FocusedInput = 0
			m.CurrentView = models.ProjectListView
		}
		return m, nil

	case ui.KeyTab, ui.KeyShiftTab:
		if m.FocusedInput == 0 {
			m.FocusedInput = 1
			m.ProjectNameInput.Blur()
			m.ProjectDescInput.Focus()
		} else {
			m.FocusedInput = 0
			m.ProjectDescInput.Blur()
			m.ProjectNameInput.Focus()
		}
		return m, textinput.Blink

	case ui.KeyEsc:
		m.ProjectNameInput.Reset()
		m.ProjectDescInput.Reset()
		m.FocusedInput = 0
		m.CurrentView = models.ProjectListView
		return m, nil

	default:
		if m.FocusedInput == 0 {
			m.ProjectNameInput, cmd = m.ProjectNameInput.Update(msg)
		} else {
			m.ProjectDescInput, cmd = m.ProjectDescInput.Update(msg)
		}
		return m, cmd
	}
}

func handleDeleteConfirm(m models.Model, msg tea.KeyMsg) (models.Model, tea.Cmd) {
	switch msg.String() {
	case ui.KeyYes, "Y":
		projectToDelete := m.ProjectCursor

		var newTodos []models.Todo
		for _, todo := range m.Todos {
			if todo.ProjectID != projectToDelete {
				if todo.ProjectID > projectToDelete {
					todo.ProjectID--
				}
				newTodos = append(newTodos, todo)
			}
		}
		m.Todos = newTodos

		m.Projects = append(m.Projects[:projectToDelete], m.Projects[projectToDelete+1:]...)

		if m.ProjectCursor >= len(m.Projects) && m.ProjectCursor > 0 {
			m.ProjectCursor--
		}

		m.CurrentView = models.ProjectListView
		return m, nil

	case ui.KeyNo, "N", ui.KeyEsc:
		m.CurrentView = models.ProjectListView
		return m, nil
	}
	return m, nil
}

func handleAddTodoInput(m models.Model, msg tea.KeyMsg) (models.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg.String() {
	case ui.KeyEnter:
		if m.TextInput.Value() != "" {
			newID := m.NextTodoID()
			newTodo := models.NewTodo(newID, m.TextInput.Value(), m.SelectedProject)
			m.Todos = append(m.Todos, *newTodo)
			m.Projects[m.SelectedProject].TodoCount++
			m.TextInput.Reset()
		}
		m.InputMode = false
		m.CurrentView = models.TodoListView
		return m, nil

	case ui.KeyEsc:
		m.InputMode = false
		m.CurrentView = models.TodoListView
		m.TextInput.Reset()
		return m, nil

	default:
		m.TextInput, cmd = m.TextInput.Update(msg)
		return m, cmd
	}
}

func handleProjectListInput(m models.Model, msg tea.KeyMsg) (models.Model, tea.Cmd) {
	switch msg.String() {
	case ui.KeyCtrlC, ui.KeyQuit:
		return m, tea.Quit

	case ui.KeyUp, ui.KeyK:
		if m.ProjectCursor > 0 {
			m.ProjectCursor--
		}

	case ui.KeyDown, ui.KeyJ:
		if m.ProjectCursor < len(m.Projects)-1 {
			m.ProjectCursor++
		}

	case ui.KeyEnter, ui.KeySpace:
		m.SelectedProject = m.ProjectCursor
		m.CurrentView = models.TodoListView
		m.TodoCursor = 0

	case ui.KeyAdd, ui.KeyNew:
		m.CurrentView = models.AddProjectView
		m.FocusedInput = 0
		m.ProjectNameInput.Focus()
		return m, textinput.Blink

	case ui.KeyDelete, "D":
		if len(m.Projects) > 0 {
			m.CurrentView = models.DeleteProjectConfirmView
		}

	case "w", "W":
		// Save data
		err := storage.Save(m.Projects, m.Todos, "")
		if err != nil {
			fmt.Printf("Error saving: %v\n", err)
		}
	}

	return m, nil
}

func handleTodoListInput(m models.Model, msg tea.KeyMsg) (models.Model, tea.Cmd) {
	switch msg.String() {
	case ui.KeyCtrlC, ui.KeyQuit:
		return m, tea.Quit

	case ui.KeyEsc, ui.KeyBack:
		m.CurrentView = models.ProjectListView
		m.SelectedProject = -1

	case ui.KeyUp, ui.KeyK:
		projectTodos := m.GetProjectTodos()
		if m.TodoCursor > 0 {
			m.TodoCursor--
		}
		if m.TodoCursor >= len(projectTodos) && len(projectTodos) > 0 {
			m.TodoCursor = len(projectTodos) - 1
		}

	case ui.KeyDown, ui.KeyJ:
		projectTodos := m.GetProjectTodos()
		if m.TodoCursor < len(projectTodos)-1 {
			m.TodoCursor++
		}

	case ui.KeyEnter, ui.KeySpace:
		projectTodos := m.GetProjectTodos()
		if len(projectTodos) > 0 && m.TodoCursor < len(projectTodos) {
			actualIdx := m.GetActualTodoIndex(m.TodoCursor)
			if actualIdx != -1 {
				m.Todos[actualIdx].Toggle()
			}
		}

	case ui.KeyDelete:
		projectTodos := m.GetProjectTodos()
		if len(projectTodos) > 0 && m.TodoCursor < len(projectTodos) {
			actualIdx := m.GetActualTodoIndex(m.TodoCursor)
			if actualIdx != -1 {
				m.Todos = append(m.Todos[:actualIdx], m.Todos[actualIdx+1:]...)
				m.Projects[m.SelectedProject].TodoCount--
				if m.TodoCursor >= len(m.GetProjectTodos()) && m.TodoCursor > 0 {
					m.TodoCursor--
				}
			}
		}

	case ui.KeyAdd, ui.KeyNew:
		m.InputMode = true
		m.CurrentView = models.AddTodoView
		m.TextInput.Focus()
		return m, textinput.Blink
	}

	return m, nil
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-v", "--version":
			fmt.Printf("tdo version %s\ncommit: %s\nbuilt: %s\n", version, commit, date)
			os.Exit(0)
		case "-h", "--help":
			fmt.Println("tdo - A beautiful terminal todo manager")
			fmt.Println("\nUsage:")
			fmt.Println("  tdo           Launch the app")
			fmt.Println("  tdo --version Show version")
			fmt.Println("  tdo --help    Show this help")
			os.Exit(0)
		}
	}

	storage.CleanOldBackups("", 14)

	projects, todos, err := storage.Load("")
	if err != nil {
		fmt.Printf("Error loading data: %v\n", err)
		os.Exit(1)
	}
	// Wrap the models.Model in mainModel
	initialModel := mainModel{
		Model: models.InitialModel(),
	}

	if len(projects) > 0 || len(todos) > 0 {
		initialModel.Model.LoadData(projects, todos)
	}

	p := tea.NewProgram(initialModel)

	finalModel, err := p.Run()
	if err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}

	if m, ok := finalModel.(mainModel); ok {
		if err := storage.Save(m.Projects, m.Todos, ""); err != nil {
			fmt.Printf("Error saving on exit: %v\n", err)
		}
	}
}
