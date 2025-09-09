package app

import (
	"context"
	"scheduler/internal/broker"
	"scheduler/internal/repo"
	"scheduler/internal/service"
	"time"

	"github.com/robfig/cron"
	"github.com/sirupsen/logrus"
)

const (
	moscowTimezone  = "Europe/Moscow"
	reportSchedule  = "0 0 * * *"
	shutdownTimeout = 10 * time.Second
)

var adress = []string{"kafka:9092"}

func Run() {
	conn := repo.InitDb()
	//defer conn.Close()

	producer, err := broker.NewProducer(adress)
	if err != nil {
		logrus.Fatal(err)
	}
	defer producer.Close()

	taskRepo := repo.NewTaskRepository(conn)
	userRepo := repo.NewUserRepository(conn)

	emailService := service.NewEmailService(producer)

	service := service.NewTaskService(taskRepo, userRepo, emailService)

	location, err := time.LoadLocation(moscowTimezone)
	if err != nil {
		logrus.Fatalf("failed to load location %s: "+err.Error(), moscowTimezone)
	}

	c := cron.NewWithLocation(location)

	err = c.AddFunc(reportSchedule, func() {
		err := service.GenerateAndSendReports(context.Background())
		if err != nil {
			logrus.Fatal("failed to send reports: " + err.Error())
		}
	})
	if err != nil {
		logrus.Fatal("failed to add cron job: " + err.Error())
	}

	c.Start()

	select {}
}
