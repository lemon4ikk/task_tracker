package handler

import (
	"email-sender/internal/service"
	"email-sender/internal/templates"
	"encoding/json"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	service *service.EmailServiсe
}

func NewHandler(service *service.EmailServiсe) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) HandleMessage(message []byte, offset kafka.Offset) error {
	logrus.Infof("Messsge from kafka with offset %d '%s", offset, string(message))

	var msg templates.Message
	if err := json.Unmarshal(message, &msg); err != nil {
		logrus.Errorf("error decoing JSON: %v", err)
		return err
	}

	if err := h.service.SendEmail(msg.To, msg.Subject, msg.Body); err != nil {
		return err
	}

	return nil
}
