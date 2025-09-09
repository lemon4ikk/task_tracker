package repo

import (
	"context"
	"scheduler/internal/templates"
	"time"

	"github.com/jackc/pgx/v5"
)

type TaskRepository struct {
	conn *pgx.Conn
}

func NewTaskRepository(conn *pgx.Conn) *TaskRepository {
	return &TaskRepository{
		conn: conn,
	}
}

func (tr *TaskRepository) GetUnfulfilledTasks(userId int) (*templates.TaskList, error) {
	var tasks []templates.Task

	rows, err := tr.conn.Query(context.Background(), "SELECT id, title, text, status, time FROM tasks WHERE owner_id = $1 AND status != 'completed'", userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task templates.Task
		err := rows.Scan(&task.ID, &task.Title, &task.Text, &task.Status, &task.Time)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	return &templates.TaskList{
		UserID: userId,
		Items:  tasks,
	}, nil
}

func (tr *TaskRepository) GetCompletedTasks(userId int, сompletionTime time.Time) (*templates.TaskList, error) {
	var tasks []templates.Task

	rows, err := tr.conn.Query(context.Background(), "SELECT id, title, text, status, time FROM tasks WHERE owner_id = $1 AND status = 'completed' AND time >= $2", userId, сompletionTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task templates.Task
		err := rows.Scan(&task.ID, &task.Title, &task.Text, &task.Status, &task.Time)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	return &templates.TaskList{
		UserID: userId,
		Items:  tasks,
	}, nil
}
