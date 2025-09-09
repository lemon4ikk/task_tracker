package service

import (
	"crypto/tls"
	"email-sender/internal/templates"
	"fmt"
	"net/smtp"
)

type EmailServiсe struct {
	templates.Config
}

func NewEmailService(cfg templates.Config) *EmailServiсe {
	return &EmailServiсe{
		Config: cfg,
	}
}

func (es *EmailServiсe) SendEmail(to, subject, body string) error {
	message := []byte(fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=\"utf-8\"\r\n"+
			"\r\n"+
			"%s\r\n",
		es.Config.SMTP.From, to, subject, body,
	))

	tlsConfig := &tls.Config{
		ServerName: es.Config.SMTP.Server,
	}

	conn, err := tls.Dial("tcp", fmt.Sprintf("%s:%d", es.Config.SMTP.Server, es.Config.SMTP.Port), tlsConfig)
	if err != nil {
		return fmt.Errorf("TLS connection error: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, es.Config.SMTP.Server)
	if err != nil {
		return fmt.Errorf("SMTP client error: %w", err)
	}
	defer client.Quit()

	auth := smtp.PlainAuth("", es.Config.SMTP.From, es.Config.SMTP.Password, es.Config.SMTP.Server)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP auth error: %w", err)
	}

	if err := client.Mail(es.Config.SMTP.From); err != nil {
		return fmt.Errorf("MAIL FROM error: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("RCPT TO error: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("DATA error: %w", err)
	}

	if _, err := w.Write(message); err != nil {
		return fmt.Errorf("write error: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("close error: %w", err)
	}

	return nil
}
