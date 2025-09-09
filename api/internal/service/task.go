package service

import (
	"api/internal/repo"
	"api/internal/templates"
	"context"
	"errors"
)

var (
	ErrTaskNotFound = errors.New("task doesn't exists")
)

type TaskService struct {
	repo repo.TaskRepository
}

func NewTaskService(repo repo.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
	}
}

func (t *TaskService) GetTasks(ctx context.Context, userID int) (*templates.TaskList, error) {
	tasks, err := t.repo.GetTasks(ctx, userID)
	if err != nil {
		return &templates.TaskList{}, err
	}
	if len(tasks.Items) == 0 {
		return &templates.TaskList{}, ErrTaskNotFound
	}

	return tasks, nil
}

func (t *TaskService) UpdateTask(taskID int, task templates.Task) error {
	err := t.repo.UpdateTask(taskID, task)
	if err != nil {
		return err
	}

	return nil
}

func (t *TaskService) DeleteTask(taskID int) error {
	err := t.repo.DeleteTask(taskID)
	if err != nil {
		return err
	}

	return nil
}

func (t *TaskService) CreateTask(ctx context.Context, userID int, task templates.Task) (int, error) {
	newTask := templates.Task{
		UserID: userID,
		Title:  task.Title,
		Status: "pending",
	}

	taskID, err := t.repo.CreateTask(ctx, userID, newTask)
	if err != nil {
		return 0, err
	}

	return taskID, nil
}
