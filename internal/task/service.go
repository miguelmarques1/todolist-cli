package task

type TaskService struct {
	store TaskStore
}

func NewTaskService(store TaskStore) TaskService {
	return TaskService{
		store: store,
	}
}

func (t TaskService) AddTask(title string) (*Task, error) {
	task := NewTask(title)

	output, err := t.store.Insert(task)
	if err != nil {
		return nil, err
	}

	return output, nil
}

func (t TaskService) ListTasks() ([]Task, error) {
	tasks, err := t.store.All()
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func (t TaskService) MarkAsDone(ID int) error {
	err := t.store.Update(ID, true)

	return err
}

func (t TaskService) RemoveTask(ID int) error {
	err := t.store.Delete(ID)

	return err
}
