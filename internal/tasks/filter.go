package tasks

type TaskFilter struct {
	UserID int64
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
