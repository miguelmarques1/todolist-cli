package task_test

import (
	"strings"
	"testing"
	"time"

	"todolist/internal/task"
)

func TestNewTask(t *testing.T) {
	title := "Test Task"
	tk := task.NewTask(title)

	if tk.ID != 0 {
		t.Errorf("expected ID to be 0, got %d", tk.ID)
	}
	if tk.Title != title {
		t.Errorf("expected title %s, got %s", title, tk.Title)
	}
	if tk.Done {
		t.Errorf("expected Done to be false")
	}
	if time.Since(tk.CreatedAt) > time.Second {
		t.Errorf("expected CreatedAt to be recent, got %s", tk.CreatedAt)
	}
}

func TestMarkAsDone(t *testing.T) {
	tk := task.NewTask("Test Task")
	tk.MarkAsDone()

	if !tk.Done {
		t.Errorf("expected Done to be true after MarkAsDone")
	}
}

func TestString(t *testing.T) {
	title := "Test Task"
	tk := task.NewTask(title)

	s := tk.String()
	if !strings.Contains(s, title) {
		t.Errorf("expected String() to contain title, got %s", s)
	}
	if !strings.Contains(s, "❌") {
		t.Errorf("expected String() to show ❌ for not done task, got %s", s)
	}

	tk.MarkAsDone()
	s = tk.String()
	if !strings.Contains(s, "✅") {
		t.Errorf("expected String() to show ✅ for done task, got %s", s)
	}
}
