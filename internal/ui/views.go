package ui

import (
	"fmt"
	"time"

	"github.com/vairabarath/tdo/internal/models"
)

func RenderProjectListView(m models.Model) string {
	header := ProjectHeaderStyle.Render("📁 Projects & Groups")
	s := header + "\n\n"

	for i, proj := range m.Projects {
		cursor := "  "
		if m.ProjectCursor == i {
			cursor = CursorStyle.Render("▶ ")
		}

		projectLine := fmt.Sprintf("%s %s", proj.Name, TimeStyle.Render(fmt.Sprintf("(%d tasks)", proj.TodoCount)))
		descLine := fmt.Sprintf("   %s", ProjectDescStyle.Render(proj.Description))

		if m.ProjectCursor == i {
			projectLine = SelectedStyle.Render(cursor + projectLine)
		} else {
			projectLine = cursor + ProjectItemStyle.Render(projectLine)
		}

		s += projectLine + "\n" + descLine + "\n\n"
	}

	// In RenderProjectListView
	help := HelpStyle.Render("j/k: navigate • enter: select • a/n: add project • d: delete project • w: save • q: quit")
	return s + "\n" + help + "\n"
}

func RenderTodoListView(m models.Model) string {
	projectName := m.Projects[m.SelectedProject].Name
	header := HeaderStyle.Render(fmt.Sprintf("✨ %s ", projectName))
	s := header + "\n\n"

	projectTodos := m.GetProjectTodos()

	if len(projectTodos) == 0 {
		s += HelpStyle.Render("No todos yet. Press 'a' or 'n' to add one!\n")
	} else {
		for i, todo := range projectTodos {
			cursor := "  "
			if m.TodoCursor == i {
				cursor = CursorStyle.Render("▶ ")
			}

			checked := "[ ]"
			if todo.Completed {
				checked = "[✓]"
			}

			todoText := todo.Title
			style := PendingStyle
			if todo.Completed {
				style = CompletedStyle
			}

			timeAgo := time.Since(todo.CreatedAt)
			var timeDisplay string
			if timeAgo.Hours() < 1 {
				timeDisplay = fmt.Sprintf("%dm ago", int(timeAgo.Minutes()))
			} else if timeAgo.Hours() < 24 {
				timeDisplay = fmt.Sprintf("%dh ago", int(timeAgo.Hours()))
			} else {
				timeDisplay = todo.CreatedAt.Format("Jan 2")
			}

			line := fmt.Sprintf("%s%s %s %s",
				cursor,
				checked,
				style.Render(todoText),
				TimeStyle.Render(fmt.Sprintf("(%s)", timeDisplay)),
			)

			if m.TodoCursor == i {
				line = SelectedStyle.Render(line)
			}

			s += line + "\n"
		}
	}

	completed := 0
	for _, todo := range projectTodos {
		if todo.Completed {
			completed++
		}
	}
	stats := fmt.Sprintf("\n%s",
		TitleStyle.Render(fmt.Sprintf("📊 %d/%d completed", completed, len(projectTodos))))

	help := HelpStyle.Render("j/k: move • space: toggle • a/n: add • d: delete • esc/b: back • q: quit")

	return s + stats + "\n\n" + help + "\n"
}

func RenderAddTodoView(m models.Model) string {
	projectName := m.Projects[m.SelectedProject].Name
	return fmt.Sprintf(
		"%s\n\n%s %s\n\n%s",
		HeaderStyle.Render(fmt.Sprintf("📝 Add Todo to %s", projectName)),
		InputPromptStyle.Render("›"),
		m.TextInput.View(),
		HelpStyle.Render("enter: add • esc: cancel"),
	)
}

func RenderAddProjectView(m models.Model) string {
	header := HeaderStyle.Render("New Project")
	s := header + "\n\n"

	nameLabel := "Project Name:"
	if m.FocusedInput == 0 {
		nameLabel = FocusedInputStyle.Render(nameLabel)
	} else {
		nameLabel = UnfocusedInputStyle.Render(nameLabel)
	}
	s += nameLabel + "\n"
	s += m.ProjectNameInput.View() + "\n\n"

	descLabel := "Description:"
	if m.FocusedInput == 1 {
		descLabel = FocusedInputStyle.Render(descLabel)
	} else {
		descLabel = UnfocusedInputStyle.Render(descLabel)
	}
	s += descLabel + "\n"
	s += m.ProjectDescInput.View() + "\n\n"

	help := HelpStyle.Render("tab: next field • enter: create • esc: cancel")
	return s + help + "\n"
}

func RenderDeleteConfirmView(m models.Model) string {
	projectName := m.Projects[m.ProjectCursor].Name
	todoCount := m.Projects[m.ProjectCursor].TodoCount

	header := HeaderStyle.Render("Delete Project")
	s := header + "\n\n"

	warning := ConfirmStyle.Render(fmt.Sprintf(
		"Are you sure you want to delete '%s'?\nThis will also delete %d associated todo(s).\n\nThis action cannot be undone!",
		projectName,
		todoCount,
	))

	s += warning + "\n\n"
	help := HelpStyle.Render("y: yes, delete • n/esc: cancel")

	return s + help + "\n"
}
