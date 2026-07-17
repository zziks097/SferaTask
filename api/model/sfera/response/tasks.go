package response

type ResponseTasks struct {
	Content []Task `json:"content"`
}

type Task struct {
	Number   string  `json:"number"`
	Status   string  `json:"status"`
	Priority string  `json:"priority"`
	Assignee string  `json:"assignee"`
	Worklog  Worklog `json:"worklog"`
}

type Worklog struct {
	Worklog []Worklogs `json:"worklogs"`
}

type Worklogs struct {
	Spent int  `json:"spent"`
	User  User `json:"user"`
}

type User struct {
	Id       int    `json:"id"`
	LastName string `json:"lastName"`
}
