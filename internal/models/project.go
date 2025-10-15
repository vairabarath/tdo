package models

type Project struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	TodoCount   int    `json:"todo_count"`
}

func NewProject(id int, name string, description string) *Project {
	return &Project{
		ID:          id,
		Name:        name,
		Description: description,
		TodoCount:   0,
	}
}
