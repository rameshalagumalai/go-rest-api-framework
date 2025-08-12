package tasks

import "go-to-list-server/api"

var getApiConfig = api.NewApiConfigBuilder().
	SetApiFunction(getAllTasks).
	SetIsAuthenticationNeeded(true).
	Build()

var postApiConfig = api.NewApiConfigBuilder().
	SetApiFunction(createNewTask).
	SetMessage("Task added successfully").
	SetRequestConfig(
		api.NewRequestConfig(
			func() any {
				return &createTaskPayload{}
			},
			nil,
		),
	).
	SetIsAuthenticationNeeded(true).
	Build()

var TasksResourceConfig = api.NewResourceConfigBuilder().
	SetGetConfig(getApiConfig).
	SetPostConfig(postApiConfig).
	Build()

var getTaskApiConfig = api.NewApiConfigBuilder().
	SetApiFunction(getTask).
	SetRequestConfig(
		api.NewRequestConfig(
			nil,
			nil,
		),
	).
	SetIsAuthenticationNeeded(true).
	Build()

var putTaskApiConfig = api.NewApiConfigBuilder().
	SetApiFunction(updateTask).
	SetMessage("Task updated successfully").
	SetRequestConfig(
		api.NewRequestConfig(
			func() any {
				return &createTaskPayload{}
			},
			nil,
		),
	).
	SetIsAuthenticationNeeded(true).
	Build()

var deleteTaskConfig = api.NewApiConfigBuilder().
	SetApiFunction(deleteTask).
	SetMessage("Task deleted successfully").
	SetIsAuthenticationNeeded(true).
	Build()

var TaskResourceConfig = api.NewResourceConfigBuilder().
	SetGetPathParamsObject(
		func() any {
			return &getTaskPathParams{}
		},
	).
	SetGetConfig(getTaskApiConfig).
	SetPutConfig(putTaskApiConfig).
	SetDeleteConfig(deleteTaskConfig).
	Build()
