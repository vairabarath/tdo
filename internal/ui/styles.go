package ui

import "github.com/charmbracelet/lipgloss"

var (
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D56F4")).
			Background(lipgloss.Color("#282828")).
			Padding(0, 1)

	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1).
			MarginBottom(1)

	ProjectHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FAFAFA")).
				Background(lipgloss.Color("#FFA500")).
				Padding(0, 1).
				MarginBottom(1)

	SelectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFA500")).
			Background(lipgloss.Color("#3C3C3C")).
			Padding(0, 1)

	CompletedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575")).
			Strikethrough(true)

	PendingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA"))

	CursorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF00FF")).
			Bold(true)

	TimeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			Italic(true)

	HelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			MarginTop(1)

	InputPromptStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#04B575")).
				Bold(true)

	ProjectItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FAFAFA")).
				Padding(0, 2)

	ProjectDescStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#626262")).
				Italic(true)

	FocusedInputStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFA500")).
				Bold(true)

	UnfocusedInputStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#626262"))

	ConfirmStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF0000")).
			Background(lipgloss.Color("#3C3C3C")).
			Padding(1, 2).
			MarginTop(1).
			MarginBottom(1)

	// Priority colors
	PriorityHighStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FF0000")).
				Bold(true)

	PriorityMediumStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFA500"))

	PriorityLowStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFF00"))

	PriorityNoneStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#626262"))

	TagStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00CED1")).
			Italic(true)
)
