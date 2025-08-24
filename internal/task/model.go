package task

import (
	"fmt"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

func NewTask(title string) *Task {
	return &Task{
		ID:        0,
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
	}
}

func (t *Task) MarkAsDone() {
	t.Done = true
}

func (t Task) String() string {
	status := "❌"
	if t.Done {
		status = "✅"
	}
	return fmt.Sprintf("[%d] %s %s (Criada: %s)", t.ID, status, t.Title, t.CreatedAt.Format("02/01/2006 15:04"))
}
