package notifications

import (
	"context"
	"net/smtp"
	"os"

	"github.com/rs/zerolog/log"
)

type EmailService struct {
	addr string
}

func NewEmailService() *EmailService {
	addr := os.Getenv("SMTP_ADDR")
	if addr == "" {
		addr = "localhost:1025" // Default to mailpit in dev
	}
	return &EmailService{addr: addr}
}

func (s *EmailService) SendOTP(ctx context.Context, toEmail, code string) error {
	from := "no-reply@snaileywalker.com"
	msg := []byte("To: " + toEmail + "\r\n" +
		"Subject: Tu código de acceso Snailey Walker\r\n" +
		"\r\n" +
		"Tu código de acceso es: " + code + "\r\n" +
		"Válido por 5 minutos.")

	err := smtp.SendMail(s.addr, nil, from, []string{toEmail}, msg)
	if err != nil {
		log.Error().Err(err).Msg("failed to send OTP email")
		return err
	}
	log.Info().Str("to", toEmail).Msg("OTP sent via email")
	return nil
}
