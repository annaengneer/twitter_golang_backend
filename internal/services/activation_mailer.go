package services

import (
	"context"
	"net"
	"net/smtp"
	"net/url"
	"os"
	"strings"
)

type ActivationMailer interface {
	SendActivationMail(ctx context.Context, to string, activationToken string) error
}

type SMTPActivationMailer struct {
	host       string
	port       string
	from       string
	appBaseURL string
}

func NewSMTPActivationMailerFromEnv() *SMTPActivationMailer {
	return &SMTPActivationMailer{
		host:       getEnv("SMTP_HOST", "localhost"),
		port:       getEnv("SMTP_PORT", "1025"),
		from:       getEnv("MAIL_FROM", "no-reply@golang-twitter.local"),
		appBaseURL: getEnv("APP_BASE_URL", "http://localhost:8080"),
	}
}

func (m *SMTPActivationMailer) SendActivationMail(ctx context.Context, to string, activationToken string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	activationURL, err := m.activationURL(activationToken)
	if err != nil {
		return err
	}

	message := strings.Join([]string{
		"From: " + m.from,
		"To: " + to,
		"Subject: Activate your account",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		"Please activate your account by opening this URL:",
		activationURL,
	}, "\r\n")

	return smtp.SendMail(
		net.JoinHostPort(m.host, m.port),
		nil,
		m.from,
		[]string{to},
		[]byte(message),
	)
}

func (m *SMTPActivationMailer) activationURL(activationToken string) (string, error) {
	activationURL, err := url.Parse(m.appBaseURL)
	if err != nil {
		return "", err
	}

	activationURL.Path = strings.TrimRight(activationURL.Path, "/") + "/activate"
	query := activationURL.Query()
	query.Set("token", activationToken)
	activationURL.RawQuery = query.Encode()

	return activationURL.String(), nil
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	return value
}
