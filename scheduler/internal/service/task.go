package service

import (
	"context"
	"errors"
	"fmt"
	"scheduler/internal/repo"
	"scheduler/internal/templates"
	"strings"
	"time"
)

type Email struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
	To      string `json:"to"`
}

const subject = "Отчет о задачах за сутки"

var (
	ErrTaskNotFound = errors.New("task doesn't exists")
)

type TaskService struct {
	taskRepo *repo.TaskRepository
	userRepo *repo.UserRepository
	emailer  *EmailService
}

func NewTaskService(taskRepo *repo.TaskRepository, userRepo *repo.UserRepository, emailer *EmailService) *TaskService {
	return &TaskService{
		taskRepo: taskRepo,
		userRepo: userRepo,
		emailer:  emailer,
	}
}

func (ts *TaskService) GenerateAndSendReports(ctx context.Context) error {
	users, err := ts.userRepo.GetAllUsers(ctx)
	if err != nil {
		return err
	}

	for _, user := range users {
		unfulfilledTasks, err := ts.taskRepo.GetUnfulfilledTasks(user.ID)
		if err != nil {
			return err
		}
		completedTasks, err := ts.taskRepo.GetCompletedTasks(user.ID, time.Now().Add(-24*time.Hour))
		if err != nil {
			return nil
		}

		if len(unfulfilledTasks.Items) > 0 && len(completedTasks.Items) > 0 {
			// Метод для отправки сообщения для невыполненых и выполненых задач
			err := ts.SendMessageForAllTasks(user, unfulfilledTasks, completedTasks)
			if err != nil {
				return err
			}
		} else if len(unfulfilledTasks.Items) > 0 {
			err := ts.SendMessageForUnfulfilledTasks(user, unfulfilledTasks)
			if err != nil {
				return err
			}
		} else if len(completedTasks.Items) > 0 {
			err := ts.SendMessageForCompletedTasks(user, completedTasks)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (ts *TaskService) SendMessageForAllTasks(user *templates.User, unfulfilledTasks, completedTasks *templates.TaskList) error {
	email := &Email{
		Subject: subject,
		To:      user.Email,
	}

	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("Осталось %d несделанных задач:\n", len(unfulfilledTasks.Items)))
	for n, task := range unfulfilledTasks.Items {
		builder.WriteString(fmt.Sprintf("%d %s\n", n+1, task.Title))
	}
	builder.WriteString("\n")

	builder.WriteString(fmt.Sprintf("Выполнено %d задач:\n", len(completedTasks.Items)))
	for n, task := range completedTasks.Items {
		builder.WriteString(fmt.Sprintf("%d %s\n", n+1, task.Title))
	}
	email.Body = builder.String()

	if err := ts.emailer.SendEmail(context.Background(), email); err != nil {
		return err
	}

	return nil
}

func (ts *TaskService) SendMessageForUnfulfilledTasks(user *templates.User, unfulfilledTasks *templates.TaskList) error {
	email := &Email{
		Subject: subject,
		To:      user.Email,
	}

	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("Осталось %d несделанных задач:\n", len(unfulfilledTasks.Items)))
	for n, task := range unfulfilledTasks.Items {
		builder.WriteString(fmt.Sprintf("%d %s\n", n+1, task.Title))
	}
	email.Body = builder.String()

	if err := ts.emailer.SendEmail(context.Background(), email); err != nil {
		return err
	}

	return nil
}

func (ts *TaskService) SendMessageForCompletedTasks(user *templates.User, completedTasks *templates.TaskList) error {
	email := &Email{
		Subject: subject,
		To:      user.Email,
	}

	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("Выполнено %d задач:\n", len(completedTasks.Items)))
	for n, task := range completedTasks.Items {
		builder.WriteString(fmt.Sprintf("%d %s\n", n+1, task.Title))
	}
	email.Body = builder.String()

	if err := ts.emailer.SendEmail(context.Background(), email); err != nil {
		return err
	}

	return nil
}
