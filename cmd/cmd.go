package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"todolist/internal/task"

	"github.com/urfave/cli"
)

type Application struct {
	service task.TaskService
}

func NewApplication(service task.TaskService) Application {
	return Application{
		service: service,
	}
}

func (a Application) Init() (app *cli.App) {
	app = cli.NewApp()
	app.Name = "Todo List CLI"
	app.Usage = "A simple and fast command-line Todo List application built in Go, allowing users to manage tasks efficiently from the terminal."

	app.Commands = []cli.Command{
		{
			Name:   "add",
			Usage:  "Add Task",
			Action: a.AddTask,
		},
		{
			Name:   "list",
			Usage:  "List Tasks",
			Action: a.ListTasks,
		},
		{
			Name:   "done",
			Usage:  "Mark Task as Done",
			Action: a.MarkAsDone,
		},
		{
			Name:   "remove",
			Usage:  "Remove Task from Todo List",
			Action: a.DeleteTask,
		},
	}

	return app
}

func (a Application) AddTask(c *cli.Context) error {
	if c.NArg() == 0 {
		return fmt.Errorf("please provide a task description")
	}

	taskTitle := c.Args().Get(0)
	task, err := a.service.AddTask(taskTitle)
	if err != nil {
		return fmt.Errorf("error adding task %w", err)
	}

	fmt.Printf("Task Added\n%s", task.String())
	return nil
}

func (a Application) ListTasks(c *cli.Context) error {
	tasks, err := a.service.ListTasks()
	if err != nil {
		return fmt.Errorf("error listing tasks %w", err)
	}

	var sb strings.Builder
	for _, task := range tasks {
		sb.WriteString(task.String())
		sb.WriteString("\n")
	}

	fmt.Printf("Tasks List\n%s", sb.String())
	return nil
}

func (a Application) MarkAsDone(c *cli.Context) error {
	if c.NArg() == 0 {
		return fmt.Errorf("please provide an ID to identify the task")
	}

	ID, err := strconv.Atoi(c.Args().Get(0))
	if err != nil {
		return fmt.Errorf("ID provided is not valid")
	}

	err = a.service.MarkAsDone(ID)
	if err != nil {
		return fmt.Errorf("error marking task as done %w", err)
	}

	fmt.Println("Task marked as done")
	return nil
}

func (a Application) DeleteTask(c *cli.Context) error {
	if c.NArg() == 0 {
		return fmt.Errorf("please provide an ID to identify the task")
	}

	ID, err := strconv.Atoi(c.Args().Get(0))
	if err != nil {
		return fmt.Errorf("ID provided is not valid")
	}

	err = a.service.RemoveTask(ID)
	if err != nil {
		return fmt.Errorf("error removing task %w", err)
	}

	fmt.Println("Task Removed")
	return nil
}
