package handlers

import (
	"api/internal/service"
	"api/internal/templates"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/labstack/echo/v4"
)

var ErrUserNotFound = errors.New("user not found")

type taskInput struct {
	Title  string `json:"title" validate:"required"`
	Status string `json:"status"`
	Text   string `json:"text"`
}

type TaskHandler struct {
	service service.TaskService
}

func NewTaskHandler(service service.TaskService) *TaskHandler {
	return &TaskHandler{
		service: service,
	}
}

func (t *TaskHandler) GetTasks(c echo.Context) error {
	claimsIface := c.Get("user")
	if claimsIface == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "not authorized",
		})
	}

	claims, ok := claimsIface.(jwt.MapClaims)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "invalid claims",
		})
	}

	sub, ok := claims["sub"].(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "invalid sub claim",
		})
	}
	userID, err := strconv.Atoi(sub)

	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid user id"})
	}
	tasks, err := t.service.GetTasks(c.Request().Context(), userID)

	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not get user"})
	}

	return c.JSON(http.StatusOK, tasks.Items)
}

func (t *TaskHandler) CreateTask(c echo.Context) error {
	var task taskInput

	claimsIface := c.Get("user")
	if claimsIface == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "not authorized",
		})
	}

	claims, ok := claimsIface.(jwt.MapClaims)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "invalid claims",
		})
	}

	sub, ok := claims["sub"].(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "invalid sub claim",
		})
	}
	userID, err := strconv.Atoi(sub)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid user id"})
	}

	if err := c.Bind(&task); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "invalid request body",
		})
	}

	taskID, err := t.service.CreateTask(c.Request().Context(), userID, templates.Task{Title: task.Title})
	if err != nil {
		c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "task don't created",
		})
	}

	currentTime := time.Now()

	newTask := templates.Task{
		ID:     taskID,
		Title:  task.Title,
		Text:   task.Text,
		Status: "panding",
		Time:   currentTime,
	}

	c.JSON(http.StatusCreated, newTask)

	return nil
}

func (t *TaskHandler) UpdateTask(c echo.Context) error {
	taskID, err := strconv.Atoi(c.Param("taskID"))

	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "invalid task ID",
		})
	}

	var task templates.Task

	err = json.NewDecoder(c.Request().Body).Decode(&task)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "invalid request body",
		})
	}

	if task.Title == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "invalid title",
		})
	}

	err = t.service.UpdateTask(taskID, task)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "failed udpate task",
		})
	}

	return nil
}

func (t *TaskHandler) DeleteTask(c echo.Context) error {
	taskID, err := strconv.Atoi(c.Param("taskID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, map[string]string{
			"message": "invalid task ID",
		})
	}

	t.service.DeleteTask(taskID)

	return nil
}
