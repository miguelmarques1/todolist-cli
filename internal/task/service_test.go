package task_test

import (
	"testing"
	"todolist/internal/store"
	"todolist/internal/task"
)

func TestTaskService(t *testing.T) {
	mock := store.NewMockStore()
	service := task.NewTaskService(&mock)

	t.Run("AddTask", func(t *testing.T) {
		task1, err := service.AddTask("Primeira tarefa")
		if err != nil {
			t.Fatalf("erro ao adicionar task: %v", err)
		}
		if task1.ID != 1 {
			t.Errorf("esperava ID 1, obteve %d", task1.ID)
		}

		task2, _ := service.AddTask("Segunda tarefa")
		if task2.ID != 2 {
			t.Errorf("esperava ID 2, obteve %d", task2.ID)
		}
	})

	t.Run("ListTasks", func(t *testing.T) {
		tasks, err := service.ListTasks()
		if err != nil {
			t.Fatalf("erro ao listar tasks: %v", err)
		}
		if len(tasks) != 2 {
			t.Errorf("esperava 2 tasks, obteve %d", len(tasks))
		}
	})

	t.Run("MarkAsDone", func(t *testing.T) {
		err := service.MarkAsDone(1)
		if err != nil {
			t.Fatalf("erro ao marcar task como done: %v", err)
		}

		task, _ := service.ListTasks()
		if !task[0].Done {
			t.Errorf("esperava task 1 marcada como done")
		}

		// Teste de ID inexistente
		err = service.MarkAsDone(99)
		if err == nil {
			t.Errorf("esperava erro ao marcar ID inexistente")
		}
	})

	t.Run("RemoveTask", func(t *testing.T) {
		err := service.RemoveTask(1)
		if err != nil {
			t.Fatalf("erro ao remover task: %v", err)
		}

		tasks, _ := service.ListTasks()
		if len(tasks) != 1 {
			t.Errorf("esperava 1 task restante, obteve %d", len(tasks))
		}

		// Teste de ID inexistente
		err = service.RemoveTask(99)
		if err == nil {
			t.Errorf("esperava erro ao remover ID inexistente")
		}
	})
}
