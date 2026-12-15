package notifier

import (
	"context"
	"fmt"
	"landing-backend/internal/models"
	"net/smtp"
)

type EmailNotifier struct {
	host     string
	port     string
	username string
	password string
	to       string
}

func NewEmailNotifier(host, port, username, password, to string) *EmailNotifier {
	return &EmailNotifier{
		host:     host,
		port:     port,
		username: username,
		password: password,
		to:       to,
	}
}

func (e *EmailNotifier) Notify(ctx context.Context, lead models.Lead) error {
	subject := "Новая заявка с сайта Энергомаш"
	body := fmt.Sprintf("Имя: %s\nТелефон: %s\nЗадача: %s\n", lead.Name, lead.Phone, lead.Description)

	msg := []byte("To: " + e.to + "\r\n" + "Subject: " + subject + "\r\n" + "MIME-Version: 1.0; \r\n" + "Content-Type: text/plain; charset=\"UTF-8\";\r\n" + "\r\n" + body)

	auth := smtp.PlainAuth("", e.username, e.password, e.host)

	addr := e.host + ":" + e.port
	err := smtp.SendMail(addr, auth, e.username, []string{e.to}, msg)
	if err != nil {
		return fmt.Errorf("Ошибка отправки email: %w", err)
	}
	return nil
}
