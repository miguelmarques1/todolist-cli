package store

import (
	"encoding/json"
	"os"
	"todolist/internal/errors"
	"todolist/internal/task"
)

type JsonTaskStore struct{}

func NewJsonTaskStore() JsonTaskStore {
	return JsonTaskStore{}
}

func (s JsonTaskStore) Insert(t *task.Task) (*task.Task, error) {
	tasks, err := s.readFile()
	if err != nil {
		return nil, errors.ErrStoreReadFail
	}

	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	t.ID = maxID + 1

	tasks = append(tasks, *t)

	err = s.writeFile(tasks)
	if err != nil {
		return nil, errors.ErrStoreWriteFail
	}

	return t, nil
}

func (s JsonTaskStore) Update(ID int, done bool) error {
	tasks, err := s.readFile()
	if err != nil {
		return errors.ErrStoreReadFail
	}

	found := false
	for i := range tasks {
		if tasks[i].ID == ID {
			tasks[i].MarkAsDone()
			found = true
			break
		}
	}

	if !found {
		return errors.ErrTaskNotFound
	}

	err = s.writeFile(tasks)

	return err
}

func (s JsonTaskStore) Find(ID int) (*task.Task, error) {
	tasks, err := s.readFile()
	if err != nil {
		return nil, errors.ErrStoreReadFail
	}

	for i := range tasks {
		if tasks[i].ID == ID {
			return &tasks[i], nil
		}
	}
	return nil, errors.ErrTaskNotFound
}

func (s JsonTaskStore) All() ([]task.Task, error) {
	tasks, err := s.readFile()
	if err != nil {
		return nil, errors.ErrStoreReadFail
	}

	return tasks, nil
}

func (s JsonTaskStore) Delete(ID int) error {
	tasks, err := s.readFile()
	if err != nil {
		return errors.ErrStoreReadFail
	}

	for i, task := range tasks {
		if task.ID == ID {
			tasks = append(tasks[:i], tasks[i+1:]...)
		}
	}

	err = s.writeFile(tasks)
	if err != nil {
		return errors.ErrStoreWriteFail
	}

	return nil
}

func (s JsonTaskStore) readFile() ([]task.Task, error) {
	data, err := os.ReadFile("data/tasks.json")
	if err != nil {
		return nil, err
	}

	var tasks []task.Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, errors.ErrStoreReadFail
	}

	return tasks, nil
}

func (s JsonTaskStore) writeFile(tasks []task.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile("data/tasks.json", data, 0644)
	if err != nil {
		return err
	}

	return nil
}
