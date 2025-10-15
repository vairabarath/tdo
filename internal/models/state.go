package models

import "github.com/charmbracelet/bubbles/textinput"

type ViewState int

const (
	ProjectListView ViewState = iota
	TodoListView
	AddTodoView
	AddProjectView
	DeleteProjectConfirmView
	SearchView
	StatisticsView
)

type Model struct {
	//View state
	CurrentView     ViewState
	SelectedProject int

	//Data
	Projects      []Project
	ProjectCursor int
	Todos         []Todo
	TodoCursor    int

	//Input fields
	TextInput        textinput.Model
	ProjectNameInput textinput.Model
	ProjectDescInput textinput.Model
	FocusedInput     int
	InputMode        bool

	//Feature states
	SearchQuery    string
	FileteredTodos []Todo
}

func InitialModel() Model {
	//Todo input
	ti := textinput.New()
	ti.Placeholder = "Enter new todo..."
	ti.CharLimit = 156
	ti.Width = 50

	//Project name input
	pni := textinput.New()
	pni.Placeholder = "project name..."
	pni.CharLimit = 50
	pni.Width = 50

	//Project description input
	pdi := textinput.New()
	pdi.Placeholder = "project description..."
	pdi.CharLimit = 100
	pdi.Width = 50

	//Initialize with sample data
	projects := []Project{
		{ID: 0, Name: "Untitled", Description: "An Untitled sample project", TodoCount: 0},
	}

	todos := []Todo{
		*NewTodo(0, "Sample Todo", 0),
	}

	//Count todos per project
	for i := range projects {
		count := 0
		for _, todo := range todos {
			if todo.ProjectID == i {
				count++
			}
		}
		projects[i].TodoCount = count
	}

	return Model{
		CurrentView:      ProjectListView,
		Projects:         projects,
		ProjectCursor:    0,
		Todos:            todos,
		TodoCursor:       0,
		TextInput:        ti,
		ProjectNameInput: pni,
		ProjectDescInput: pdi,
		FocusedInput:     0,
		InputMode:        false,
		SelectedProject:  -1,
		SearchQuery:      "",
		FileteredTodos:   []Todo{},
	}
}

func (m *Model) GetDataForSave() ([]Project, []Todo) {
	return m.Projects, m.Todos
}

func (m *Model) LoadData(projects []Project, todos []Todo) {
	m.Projects = projects
	m.Todos = todos

	// Recalculate todo counts for each project
	for i := range m.Projects {
		count := 0
		for _, todo := range m.Todos {
			if todo.ProjectID == i {
				count++
			}
		}
		m.Projects[i].TodoCount = count
	}
}

func (m *Model) GetProjectTodos() []Todo {
	var projectTodos []Todo
	for _, todo := range m.Todos {
		if todo.ProjectID == m.SelectedProject {
			projectTodos = append(projectTodos, todo)
		}
	}
	return projectTodos
}

func (m *Model) GetActualTodoIndex(relativeCursor int) int {
	count := 0
	for i, todo := range m.Todos {
		if todo.ProjectID == m.SelectedProject {
			if count == relativeCursor {
				return i
			}
			count++
		}
	}
	return -1
}

func (m *Model) NextTodoID() int {
	maxID := -1
	for _, todo := range m.Todos {
		if todo.ID > maxID {
			maxID = todo.ID
		}
	}
	return maxID + 1
}

func (m *Model) NewProjectID() int {
	maxID := -1
	for _, proj := range m.Projects {
		if proj.ID > maxID {
			maxID = proj.ID
		}
	}
	return maxID + 1
}

func (m *Model) NextProjectID() int {
	maxID := -1
	for _, proj := range m.Projects {
		if proj.ID > maxID {
			maxID = proj.ID
		}
	}
	return maxID + 1
}
