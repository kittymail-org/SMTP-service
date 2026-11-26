package smtp

import (
	"bytes"
	"errors"
	"io"
	"net/mail"
	"strings"
	"time"

	"github.com/emersion/go-smtp"

	"kittymail.org/imap-smtp/internal/env"
)

func (s *SMTPSession) Mail(from string, opts *smtp.MailOptions) error {
	if s.User == nil {
		return smtp.ErrAuthRequired
	}
	fromCut, domain, found := strings.Cut(from, "@")
	if !found || s.User.Name != fromCut || domain != env.Get("SMTP_DOMAIN", "example.com") {
		return smtp.ErrAuthFailed
	}

	s.From = from
	s.To = nil

	return nil
}

func (s *SMTPSession) Rcpt(to string, opts *smtp.RcptOptions) error {
	toCut, domain, found := strings.Cut(to, "@")
	if !found || domain != env.Get("SMTP_DOMAIN", "example.com") {
		return errors.New("Recipient is not a local user")
	}

	_, err := s.API.Login(toCut, []byte(""))

	if err != nil {
		return err
	}

	s.To = append(s.To, toCut)

	return nil
}

func (s *SMTPSession) Reset() {
	s.From = ""
	s.To = []string{}
}

func (s *SMTPSession) Data(r io.Reader) error {
	if s.From == "" {
		return errors.New("No sender specified")
	}
	if len(s.To) == 0 {
		return errors.New("No recipients specified")
	}

	raw, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return err
	}

	var scheduledAt *time.Time

	if value := msg.Header.Get(env.Get("SCHEDULED_AT_HEADER", "X-Kittymail-Scheduled-At")); value != "" {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return errors.New("Invalid scheduled-at timestamp")
		}

		parsed = parsed.UTC()
		scheduledAt = &parsed
	}

	s.API.CreateMessage(s.User.Name, s.To, raw, []string{}, scheduledAt)

	return nil
}
