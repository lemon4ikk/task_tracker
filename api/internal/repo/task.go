package repo

import (
	"api/internal/templates"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var (
	ErrTasksNotFound = errors.New("tasks not found")
)

type TaskRepository struct {
	conn *pgx.Conn
}

func NewTaskRepository(conn *pgx.Conn) *TaskRepository {
	return &TaskRepository{
		conn: conn,
	}
}

func (tr *TaskRepository) GetTasks(ctx context.Context, userId int) (*templates.TaskList, error) {
	var tasks []templates.Task

	rows, err := tr.conn.Query(ctx, "SELECT id, title, text, status, time FROM tasks WHERE owner_id = $1", userId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTasksNotFound
		}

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

func (tr *TaskRepository) CreateTask(ctx context.Context, userID int, task templates.Task) (int, error) {
	tx, err := tr.conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())

	var taskID int
	err = tx.QueryRow(ctx, "INSERT INTO tasks (owner_id, status, title, text, time) VALUES ($1, '', $2, 'new', now()) RETURNING id", userID, task.Title).Scan(&taskID)
	if err != nil {
		return 0, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return 0, errors.New("error committing database transaction")
	}

	return taskID, nil
}

func (tr *TaskRepository) UpdateTask(taskID int, task templates.Task) error {
	tx, err := tr.conn.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(context.Background(), "UPDATE tasks SET title = $1, status=$2, text=$3, time=$4 WHERE id = $5", task.Title, task.Status, task.Text, task.Time, taskID)
	if err != nil {
		return err
	}

	err = tx.Commit(context.Background())
	if err != nil {
		return errors.New("error committing database transaction")
	}

	return nil
}

func (tr *TaskRepository) DeleteTask(taskId int) error {
	tx, err := tr.conn.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(context.Background(), "DELETE FROM tasks WHERE id = $1", taskId)
	if err != nil {
		return err
	}

	err = tx.Commit(context.Background())
	if err != nil {
		return errors.New("error committing database transaction")
	}

	return nil
}
