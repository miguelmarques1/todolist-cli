package task

type TaskStore interface {
	Insert(task *Task) (*Task, error)
	Update(id int, done bool) error
	Find(id int) (*Task, error)
	All() ([]Task, error)
	Delete(ID int) error
}
