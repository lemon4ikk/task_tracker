package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"scheduler/internal/broker"
)

/* const (
	topic = "EMAIL_SENDING_TASKS"
)
*/

var topic = os.Getenv("KAFKA_TOPIC")

type EmailService struct {
	producer *broker.Producer
}

func NewEmailService(producer *broker.Producer) *EmailService {
	return &EmailService{
		producer: producer,
	}
}

func (s *EmailService) SendEmail(ctx context.Context, email *Email) error {
	data, err := json.Marshal(email)
	if err != nil {
		return fmt.Errorf("failed to marshal email data: %w", err)
	}

	if err = s.producer.Produce(data, topic); err != nil {
		return fmt.Errorf("failed to produce message: %w", err)
	}

	return nil
}
