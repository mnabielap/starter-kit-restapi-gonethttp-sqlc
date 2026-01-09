package services

import (
	"fmt"
	"net/smtp"

	"starter-kit-restapi-gonethttp-sqlc/internal/config"
	"starter-kit-restapi-gonethttp-sqlc/pkg/logger"
)

type EmailService interface {
	SendEmail(to, subject, body string) error
}

type emailService struct {
	cfg *config.Config
}

func NewEmailService(cfg *config.Config) EmailService {
	return &emailService{cfg: cfg}
}

func (s *emailService) SendEmail(to, subject, body string) error {
	// Skip email sending in local development if credentials aren't set
	if s.cfg.Env == "development" && s.cfg.SMTP.Host == "" {
		logger.Log.Info("Mock Email Sent", "to", to, "subject", subject)
		return nil
	}

	auth := smtp.PlainAuth("", s.cfg.SMTP.Username, s.cfg.SMTP.Password, s.cfg.SMTP.Host)

	msg := []byte(fmt.Sprintf("To: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-Version: 1.0\r\n"+
		"Content-Type: text/plain; charset=\"utf-8\"\r\n"+
		"\r\n"+
		"%s\r\n", to, subject, body))

	addr := fmt.Sprintf("%s:%d", s.cfg.SMTP.Host, s.cfg.SMTP.Port)

	err := smtp.SendMail(addr, auth, s.cfg.SMTP.From, []string{to}, msg)
	if err != nil {
		logger.Log.Error("Failed to send email", "error", err)
		return err
	}

	return nil
}