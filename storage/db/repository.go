package db

import (
	"SferaTasks/storage/entity"
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"log"
)

type TaskStore interface {
	InsertTaskIntoDatabase(entity.Task) error
	GetTaskBTaskDetailsByID(int) (*entity.Task, error)
	GetAllTaskDetails(int) (*[]entity.Task, error)
	UpdateTaskDetails(int, entity.Task) error
	DeleteTaskFromDatabase(int) error
}

func GetConnection(username, password, host, port, dbName string) (*pgx.Conn, error) {
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", username, password, host, port, dbName)
	conn, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func InsertTaskIntoDatabase(conn *pgx.Conn, taskDetails entity.Task) error {
	query := `
        INSERT INTO worklog (user_id, issue_id, time_spent) VALUES (@user_id, @issue_id, @time_spent)
    `
	// Define the named arguments for the query.
	args := pgx.NamedArgs{
		"user_id":    taskDetails.User,
		"issue_id":   taskDetails.ID,
		"time_spent": taskDetails.TimeSpent,
	}
	// Execute the query with named arguments to insert the book details into the database.
	_, err := conn.Exec(context.Background(), query, args)
	if err != nil {
		log.Println("Error Inserting Book Details")
		return err
	}
	return nil

}

func ExistTaskIntoDatabase(conn *pgx.Conn, taskDetails entity.Task) (bool, error) {
	query := `
        SELECT EXIST(SELECT issue_id FROM worklog WHERE issue_id = @issue_id)
    `
	args := pgx.NamedArgs{
		"issue_id": taskDetails.ID,
	}
	row := conn.QueryRow(context.Background(), query, args)
	var result bool

	err := row.Scan(&result)
	if err != nil {
		log.Printf("Error getting data")
		return false, err
	}
	return result, nil
}
