package smtp

import (
	"errors"
	"strings"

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
