package tasks

type createTaskPayload struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type getTaskPathParams struct {
	TaskID int `json:"taskID,string"`
}
