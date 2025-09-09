package templates

import "time"

type Task struct {
	ID     int       `json:"id"`
	Title  string    `json:"title"`
	UserID int       `json:"user_id"`
	Text   string    `json:"text"`
	Status string    `json:"status"`
	Time   time.Time `json:"time"`
}

type TaskList struct {
	UserID int    `json:"user_id"`
	Items  []Task `json:"items"`
}
