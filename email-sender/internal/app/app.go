package app

import (
	"email-sender/internal/broker"
	"email-sender/internal/handler"
	"email-sender/internal/service"
	"email-sender/internal/templates"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/sirupsen/logrus"
)

var topic = os.Getenv("KAFKA_TOPIC")

var adress = "kafka:9092"

func Run() {
	brokers := adress
	port := os.Getenv("SMTP_PORT")

	fmt.Println("Brokers:", brokers)
	fmt.Println("Topic:", topic)
	fmt.Println("Port:", port)

	p, err := strconv.Atoi(port)
	if err != nil {
		panic(err)
	}

	kafkaCfg := templates.KafkaConfig{
		Brokers: brokers,
		Topic:   topic,
	}

	smtpCfg := templates.SMTPConfig{
		From:     os.Getenv("SMTP_FROM"),
		Password: os.Getenv("SMTP_PASSWORD"),
		Server:   os.Getenv("SMTP_SERVER"),
		Port:     p,
	}

	cfg := templates.Config{
		Kafka: kafkaCfg,
		SMTP:  smtpCfg,
	}

	service := service.NewEmailService(cfg)
	h := handler.NewHandler(service)

	c, err := broker.NewConsumer(h, adress)
	if err != nil {
		logrus.Fatal(err)
	}
	c, err = c.TopicSign(topic)
	if err != nil {
		logrus.Fatal(err)
	}
	go func() {
		c.Start()
	}()

	signChan := make(chan os.Signal, 1)
	signal.Notify(signChan, syscall.SIGINT, syscall.SIGTERM)

	<-signChan
	logrus.Fatal(c.Stop())
}
