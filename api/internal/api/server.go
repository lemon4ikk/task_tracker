package api

import (
	"api/internal/handlers"
	m "api/internal/middlewire"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Server struct {
	UserHandler *handlers.UserHandler
	TaskHandler *handlers.TaskHandler
}

func NewServer(UserHandler *handlers.UserHandler, TaskHandelr *handlers.TaskHandler) *Server {
	return &Server{
		UserHandler: UserHandler,
		TaskHandler: TaskHandelr,
	}
}

func (s *Server) Run() {
	e := echo.New()

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://158.255.6.222:3000"},
		AllowMethods:     []string{echo.GET, echo.POST, echo.PATCH, echo.DELETE},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	api := e.Group("/api")
	// User
	api.POST("/user", s.UserHandler.RegisterUser)
	api.GET("/user", s.UserHandler.GetCurrentUser, m.AuthMiddleware)

	// Auth
	api.POST("/auth/login", s.UserHandler.LoginUser)

	// Tasks
	api.GET("/tasks", s.TaskHandler.GetTasks, m.AuthMiddleware)
	api.POST("/tasks", s.TaskHandler.CreateTask, m.AuthMiddleware)
	api.PATCH("/tasks/:taskID", s.TaskHandler.UpdateTask, m.AuthMiddleware)
	api.DELETE("/tasks/:taskID", s.TaskHandler.DeleteTask, m.AuthMiddleware)

	if err := e.Start(":8080"); err != nil {
		e.Logger.Fatalf("Shutting down the server", err)
	}
}
