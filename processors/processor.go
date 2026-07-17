package processors

import (
	"SferaTasks/api/client"
	"SferaTasks/api/model/sfera/request"
	"SferaTasks/api/model/sfera/response"
	"SferaTasks/config"
	"SferaTasks/storage/db"
	"SferaTasks/storage/entity"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
)

const (
	bazarnovav  = 347
	grishanovme = 363
	dzhigantek  = 1267
)

func GetNewTasks(u *request.AuthUser, url string) *response.ResponseTasks {
	res, err := client.SendRequest("GET", url+"/app/tasks/api/v1/entities?query=assignee%20in%20%28%20%27bazarnovav%40pochtabank.ru%27%2C%27dzhigantek%40pochtabank.ru%27%29&size=100", nil, u)
	log.Printf("status code: %d", res.StatusCode)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			println("cannot close body")
		}
	}(res.Body)

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatalf("Error reading response body: %v", err)
	}
	var responseTasks response.ResponseTasks
	err = json.Unmarshal(resBody, &responseTasks)
	if err != nil {
		log.Fatalf("Error unmarshalling tasks: %v", err)
	}
	return &responseTasks
}

func CastToEntites(tasks *response.ResponseTasks) *[]entity.Task {
	tikets := tasks.Content
	var enTasks []entity.Task
	for _, tiket := range tikets {
		var task entity.Task
		task.User = tiket.Assignee
		task.ID = tiket.Number
		works := tiket.Worklog.Worklog
		if len(works) > 0 {
			for _, work := range works {
				if work.User.Id == GetIdUser(tiket.Assignee) {
					task.TimeSpent = work.Spent
				}

			}
		}
		enTasks = append(enTasks, task)
	}
	return &enTasks
}

func GetIdUser(user string) int {
	switch user {
	case "dzhigantek@pochtabank.ru":
		return dzhigantek
	case "bazarnovav@gmail.com":
		return bazarnovav
	case "grishanovme@gmail.com":
		return grishanovme

	}
	return 0
}

func SaveEntities(tasks *[]entity.Task, username string, password string, hostname string, port string, dbname string) {
	conn, err := db.GetConnection(username, password, hostname, port, dbname)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(context.Background())
	for _, task := range *tasks {
		exist, err := db.ExistTaskIntoDatabase(conn, task)
		if err != nil {
			log.Fatal(err)
			return
		}
		if !exist {
			err := db.InsertTaskIntoDatabase(conn, task)
			if err != nil {
				return
			}
		}
	}
}

func ProcessNewTask(config *config.Config) {
	user := request.AuthUser{Username: config.Api.Username, Password: DecodeBase64(config.Api.Password)}
	tikets := GetNewTasks(&user, config.Api.URL)
	tasks := CastToEntites(tikets)
	SaveEntities(tasks, config.Database.User, DecodeBase64(config.Database.Password), config.Database.Host, config.Database.Port, config.Database.DBName)
}

func DecodeBase64(str string) string {
	data, err := base64.StdEncoding.DecodeString(str)
	if err != nil {
		log.Fatalf("failed to decode base64 encoded string: %v", err)
	}
	return string(data)
}
