// Package mail owns outbound email delivery.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"mime"
	"mime/quotedprintable"
	netmail "net/mail"
	"net/smtp"
	"strings"

	"aura.local/aura/apps/api/internal/core/setup"
	"aura.local/aura/apps/api/internal/platform/config"
)

// SMTPMailer sends authentication email through SMTP.
type SMTPMailer struct {
	cfg config.SMTPConfig
}

// NewSMTPMailer creates an SMTP mailer.
func NewSMTPMailer(cfg config.SMTPConfig) SMTPMailer {
	return SMTPMailer{cfg: cfg}
}

// SMTPSettingsSource loads runtime SMTP settings.
type SMTPSettingsSource interface {
	LoadSMTPSettings(ctx context.Context) (setup.SMTPSettings, bool, error)
}

// DynamicSMTPMailer sends email with setup-time SMTP settings when available.
type DynamicSMTPMailer struct {
	source   SMTPSettingsSource
	fallback config.SMTPConfig
}

// NewDynamicSMTPMailer creates a mailer that prefers persisted runtime settings.
func NewDynamicSMTPMailer(source SMTPSettingsSource, fallback config.SMTPConfig) DynamicSMTPMailer {
	return DynamicSMTPMailer{source: source, fallback: fallback}
}

// SendVerificationCode sends a localized verification code email.
func (m DynamicSMTPMailer) SendVerificationCode(ctx context.Context, email, code, purpose, locale string) error {
	settings, ok, err := m.source.LoadSMTPSettings(ctx)
	if err != nil {
		return err
	}
	if ok {
		return NewSMTPMailer(configFromSetup(settings)).SendVerificationCode(ctx, email, code, purpose, locale)
	}
	return NewSMTPMailer(m.fallback).SendVerificationCode(ctx, email, code, purpose, locale)
}

// SetupMailTester sends first-run test messages.
type SetupMailTester struct{}

// NewSetupMailTester creates a setup mail tester.
func NewSetupMailTester() SetupMailTester {
	return SetupMailTester{}
}

// SendSetupTestEmail sends a test email with submitted SMTP settings.
func (SetupMailTester) SendSetupTestEmail(ctx context.Context, smtp setup.SMTPSettings, recipient, locale string) error {
	return NewSMTPMailer(configFromSetup(smtp)).SendSetupTestEmail(ctx, recipient, locale)
}

// SendVerificationCode sends a localized verification code email.
func (m SMTPMailer) SendVerificationCode(ctx context.Context, email, code, purpose, locale string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	subject := "Aura verification code"
	body := fmt.Sprintf("Your Aura verification code is %s. It expires in 10 minutes.", code)
	if locale == "zh-CN" {
		subject = "Aura 邮箱验证码"
		body = fmt.Sprintf("你的 Aura 邮箱验证码是 %s。验证码将在 10 分钟后过期。", code)
	}
	return m.sendTextEmail(ctx, email, subject, body)
}

// SendSetupTestEmail sends a localized setup test email.
func (m SMTPMailer) SendSetupTestEmail(ctx context.Context, email, locale string) error {
	subject := "Aura email server test"
	body := "Aura can send email through this SMTP server."
	if locale == "zh-CN" {
		subject = "Aura 邮箱服务器测试"
		body = "Aura 已经可以通过这个 SMTP 服务器发送邮件。"
	}
	return m.sendTextEmail(ctx, email, subject, body)
}

func (m SMTPMailer) sendTextEmail(ctx context.Context, email, subject, body string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	fromAddress := m.cfg.From
	if parsed, err := netmail.ParseAddress(m.cfg.From); err == nil {
		fromAddress = parsed.Address
	}
	message := buildMessage(m.cfg.From, email, subject, body)
	var auth smtp.Auth
	if m.cfg.Username != "" {
		auth = smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	}
	if !m.cfg.StartTLS {
		return smtp.SendMail(m.cfg.Addr(), auth, fromAddress, []string{email}, message)
	}

	client, err := smtp.Dial(m.cfg.Addr())
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.StartTLS(&tls.Config{ServerName: m.cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
		return err
	}
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	if err := client.Mail(fromAddress); err != nil {
		return err
	}
	if err := client.Rcpt(email); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(message); err != nil {
		writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func configFromSetup(settings setup.SMTPSettings) config.SMTPConfig {
	return config.SMTPConfig{
		Host:     settings.Host,
		Port:     settings.Port,
		Username: settings.Username,
		Password: settings.Password,
		From:     settings.From,
		StartTLS: settings.StartTLS,
	}
}

func buildMessage(from, to, subject, body string) []byte {
	var encoded bytes.Buffer
	writer := quotedprintable.NewWriter(&encoded)
	_, _ = writer.Write([]byte(body))
	_ = writer.Close()

	headers := []string{
		"From: " + from,
		"To: " + to,
		"Subject: " + mime.QEncoding.Encode("UTF-8", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: quoted-printable",
	}
	return []byte(strings.Join(headers, "\r\n") + "\r\n\r\n" + encoded.String())
}
