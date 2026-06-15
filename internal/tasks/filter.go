package tasks

import "github.com/google/uuid"

type TaskFilter struct {
	UserID uuid.UUID
	Status *TaskStatus
	Search string
}

type Page struct {
	Limit  int
	Offset int
}

const (
	defaultPageLimit = 20
	maxPageLimit     = 100
)
