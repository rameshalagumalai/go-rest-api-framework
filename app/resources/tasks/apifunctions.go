package tasks

import (
	"go-to-list-server/api"
)

func getAllTasks(requestData *api.RequestData) (any, error) {
	return tasks, nil
}

func createNewTask(requestData *api.RequestData) (any, error) {
	var payload = requestData.GetPayload().(*createTaskPayload)

	var newTask = Task{
		Id:   getGeneratedID(),
		Name: payload.Name,
	}

	tasks = append(tasks, newTask)
	return newTask, nil
}

func getTask(requestData *api.RequestData) (any, error) {
	var pathParams = requestData.GetPathParams().(*getTaskPathParams)
	var taskID = pathParams.TaskID

	for _, task := range tasks {
		if task.Id == taskID {
			return task, nil
		}
	}

	return nil, api.NewAppError(2, "Resource not found")
}

func updateTask(requestData *api.RequestData) (any, error) {
	var pathParams = requestData.GetPathParams().(*getTaskPathParams)
	var payload = requestData.GetPayload().(*createTaskPayload)
	var taskID = pathParams.TaskID

	var i int
	var task *Task
	for i = range tasks {
		if tasks[i].Id == taskID {
			task = &tasks[i]
			break
		}
	}

	if task == nil {
		return nil, api.NewAppError(2, "Resource not found")
	}

	task.Name = payload.Name

	return task, nil
}

func deleteTask(requestData *api.RequestData) (any, error) {
	var pathParams = requestData.GetPathParams().(*getTaskPathParams)
	var taskID = pathParams.TaskID

	var found = false
	var i int
	for i = range tasks {
		if tasks[i].Id == taskID {
			found = true
			break
		}
	}

	if !found {
		return nil, api.NewAppError(2, "Resource not found")
	}

	tasks = append(tasks[:i], tasks[i+1:]...)

	return nil, nil
}
