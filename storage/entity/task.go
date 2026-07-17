package entity

import "time"

type Task struct {
	ID        string
	Time      time.Time
	User      string
	TimeSpent int
}
