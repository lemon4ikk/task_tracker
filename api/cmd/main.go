package main

import (
	"api/internal/api"
	"api/internal/broker"
	"api/internal/handlers"
	"api/internal/repo"
	"api/internal/service"
	"context"

	"github.com/sirupsen/logrus"
)

var adress = []string{"kafka:9092"}

func main() {
	db := repo.InitDb()
	defer db.Close(context.Background())

	producer, err := broker.NewProducer(adress)
	if err != nil {
		logrus.Fatal(err)
	}
	defer producer.Close()
	emailService := service.NewEmailService(producer)

	userRepo := repo.NewUserRepository(db)
	userServ := service.NewUserService(*userRepo, *emailService)
	userHandler := handlers.NewUserHandler(*userServ)

	taskRepo := repo.NewTaskRepository(db)
	taskServ := service.NewTaskService(*taskRepo)
	taskHandler := handlers.NewTaskHandler(*taskServ)

	server := api.NewServer(userHandler, taskHandler)
	server.Run()
}
