package main

import (
	"log"
	"os"
	"todolist/cmd"
	"todolist/internal/store"
	"todolist/internal/task"
)

func main() {
	store := store.NewJsonTaskStore()
	service := task.NewTaskService(store)

	application := cmd.NewApplication(service)
	cli := application.Init()

	if err := cli.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
