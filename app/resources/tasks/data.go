package tasks

type Task struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

var lastGenId = 0

var tasks = []Task{}

func getGeneratedID() int {
	lastGenId++
	return lastGenId
}
