package templates

import (
	"time"
)

type Task struct {
	ID     string    `json:"id"`
	Title  string    `json:"title"`
	Text   string    `json:"text"`
	Status string    `json:"status"`
	Time   time.Time `json:"time"`
}

type TaskList struct {
	UserID int    `json:"userId"`
	Items  []Task `json:"items"`
}
