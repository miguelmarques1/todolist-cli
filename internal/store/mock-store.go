package store

import (
	"todolist/internal/errors"
	"todolist/internal/task"
)

type MockStore struct {
	tasks []task.Task
}

func NewMockStore() MockStore {
	return MockStore{
		tasks: []task.Task{},
	}
}

func (s *MockStore) Insert(t *task.Task) (*task.Task, error) {
	maxID := 0
	for _, t := range s.tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	t.ID = maxID + 1

	s.tasks = append(s.tasks, *t)

	return t, nil
}

func (s *MockStore) Update(ID int, done bool) error {
	for i := range s.tasks {
		if s.tasks[i].ID == ID {
			s.tasks[i].MarkAsDone()
			return nil
		}
	}

	return errors.ErrTaskNotFound
}

func (s *MockStore) Find(ID int) (*task.Task, error) {
	tasks := s.tasks

	for i := range tasks {
		if tasks[i].ID == ID {
			return &tasks[i], nil
		}
	}

	return nil, errors.ErrTaskNotFound
}

func (s *MockStore) All() ([]task.Task, error) {
	return s.tasks, nil
}

func (s *MockStore) Delete(ID int) error {
	for i, task := range s.tasks {
		if task.ID == ID {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}

	return errors.ErrTaskNotFound
}
