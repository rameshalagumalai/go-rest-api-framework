package main

import (
	"fmt"
	"go-to-list-server/api"
	"go-to-list-server/app/resources/tasks"
)

func main() {
	var resourceConfigMap = map[string]api.ResourceConfig{
		"/tasks":          tasks.TasksResourceConfig,
		"/tasks/{taskID}": tasks.TaskResourceConfig,
	}

	api.InitializeApp(2323, resourceConfigMap, func() { fmt.Println("Mass") })
}
