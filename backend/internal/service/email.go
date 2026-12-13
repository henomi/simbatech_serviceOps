package service

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/henomi/simbatech-serviceOps.git/internal/domain"
)

type RegistrationOTPNotifier interface {
	SendRegistrationOTP(context.Context, string, string, time.Time) error
}

type SMTPMailer struct {
	host     string
	port     int
	username string
	password string
	from     string
}

func NewSMTPMailer(host string, port int, username, password, from string) *SMTPMailer {
	return &SMTPMailer{
		host: strings.TrimSpace(host), port: port, username: username,
		password: password, from: strings.TrimSpace(from),
	}
}

func (m *SMTPMailer) SendRegistrationOTP(ctx context.Context, email, code string, expiresAt time.Time) error {
	body := fmt.Sprintf(
		"Your Simbatech ServiceOps registration verification code is: %s\r\n\r\nThis code expires at %s UTC. If you did not request this, you can ignore this email.\r\n",
		code, expiresAt.UTC().Format(time.RFC3339),
	)
	return m.send(ctx, email, "Verify your Simbatech ServiceOps account", body)
}

func (m *SMTPMailer) SendPasswordReset(ctx context.Context, user domain.User, token string, expiresAt time.Time) error {
	body := fmt.Sprintf(
		"Your Simbatech ServiceOps password reset token is: %s\r\n\r\nThis token expires at %s UTC. If you did not request this, you can ignore this email.\r\n",
		token, expiresAt.UTC().Format(time.RFC3339),
	)
	return m.send(ctx, user.Email, "Reset your Simbatech ServiceOps password", body)
}

func (m *SMTPMailer) send(ctx context.Context, recipient, subject, body string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	from, err := mail.ParseAddress(m.from)
	if err != nil {
		return fmt.Errorf("parse SMTP sender address: %w", err)
	}
	to, err := mail.ParseAddress(recipient)
	if err != nil {
		return fmt.Errorf("parse email recipient: %w", err)
	}
	message := []byte(
		"From: " + from.String() + "\r\n" +
			"To: " + to.String() + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=UTF-8\r\n" +
			"\r\n" + body,
	)
	address := net.JoinHostPort(m.host, strconv.Itoa(m.port))
	auth := smtp.PlainAuth("", m.username, m.password, m.host)
	if m.port == 465 {
		return m.sendTLS(ctx, address, from.Address, to.Address, auth, message)
	}
	if err := smtp.SendMail(address, auth, from.Address, []string{to.Address}, message); err != nil {
		return fmt.Errorf("send SMTP email: %w", err)
	}
	return ctx.Err()
}

func (m *SMTPMailer) sendTLS(
	ctx context.Context,
	address, from, to string,
	auth smtp.Auth,
	message []byte,
) error {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	connection, err := tls.DialWithDialer(dialer, "tcp", address, &tls.Config{ServerName: m.host, MinVersion: tls.VersionTLS12})
	if err != nil {
		return fmt.Errorf("connect to SMTP server with TLS: %w", err)
	}
	defer connection.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := connection.SetDeadline(deadline); err != nil {
			return fmt.Errorf("set SMTP connection deadline: %w", err)
		}
	}
	client, err := smtp.NewClient(connection, m.host)
	if err != nil {
		return fmt.Errorf("initialize SMTP client: %w", err)
	}
	defer client.Close()
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("authenticate SMTP client: %w", err)
	}
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("set SMTP sender: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("set SMTP recipient: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("start SMTP message: %w", err)
	}
	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write SMTP message: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("finish SMTP message: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("close SMTP session: %w", err)
	}
	return nil
}
