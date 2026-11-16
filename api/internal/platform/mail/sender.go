package mail

import (
	"context"
	"fmt"
	"net"
	"net/smtp"
	"strings"
)

type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type SMTPSender struct {
	config SMTPConfig
}

func NewSMTPSender(config SMTPConfig) SMTPSender {
	return SMTPSender{config: config}
}

func (s SMTPSender) Send(_ context.Context, message Message) error {
	auth := smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.Host)
	address := net.JoinHostPort(s.config.Host, s.config.Port)
	if err := smtp.SendMail(address, auth, envelopeAddress(s.config.From), []string{message.To}, s.compose(message)); err != nil {
		return fmt.Errorf("send mail via smtp: %w", err)
	}
	return nil
}

func (s SMTPSender) compose(message Message) []byte {
	headers := []string{
		"From: " + s.config.From,
		"To: " + message.To,
		"Subject: " + message.Subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
	}
	return []byte(strings.Join(headers, "\r\n") + "\r\n\r\n" + strings.ReplaceAll(message.Body, "\n", "\r\n"))
}

func envelopeAddress(from string) string {
	if start, end := strings.Index(from, "<"), strings.Index(from, ">"); start >= 0 && end > start {
		return from[start+1 : end]
	}
	return from
}

type OutboxOnlySender struct{}

func (OutboxOnlySender) Send(context.Context, Message) error {
	return nil
}
