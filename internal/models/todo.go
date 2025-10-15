package models

import (
	"slices"
	"time"
)

type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	ProjectID int       `json:"project_id"`
	// Future fields for features
	Priority int       `json:"priority"`
	Tags     []string  `json:"tags"`
	DueDate  time.Time `json:"due_date"`
}

func NewTodo(id int, title string, projectID int) *Todo {
	return &Todo{
		ID:        id,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now(),
		ProjectID: projectID,
		Priority:  4,
		Tags:      []string{},
	}
}

func (t *Todo) Toggle() {
	t.Completed = !t.Completed
}

func (t *Todo) AddTag(tag string) {
	if slices.Contains(t.Tags, tag) {
		return
	}
	t.Tags = append(t.Tags, tag)
}

func (t *Todo) RemoveTag(tag string) {
	for i, existingTag := range t.Tags {
		if existingTag == tag {
			t.Tags = append(t.Tags[:i], t.Tags[i+1:]...)
			return
		}
	}
}
