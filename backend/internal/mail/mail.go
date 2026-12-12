// Package mail sends plain-text notification e-mails over SMTP.
package mail

import (
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strings"

	"github.com/rhai/taskmanager/backend/internal/config"
)

type Mailer struct{ cfg config.Config }

func New(cfg config.Config) *Mailer { return &Mailer{cfg: cfg} }

// Enabled is false until SMTP_HOST is configured; reminders then stay in the app.
func (m *Mailer) Enabled() bool { return m.cfg.SMTPHost != "" }

func header(v string) string { return strings.NewReplacer("\r", " ", "\n", " ").Replace(v) }

func (m *Mailer) Send(to, subject, body string) error {
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
		header(m.cfg.SMTPFrom), header(to), mime.QEncoding.Encode("utf-8", header(subject)), body)
	var a smtp.Auth
	if m.cfg.SMTPUser != "" {
		a = smtp.PlainAuth("", m.cfg.SMTPUser, m.cfg.SMTPPass, m.cfg.SMTPHost)
	}
	return smtp.SendMail(net.JoinHostPort(m.cfg.SMTPHost, m.cfg.SMTPPort), a, m.cfg.SMTPFrom, []string{to}, []byte(msg))
}
