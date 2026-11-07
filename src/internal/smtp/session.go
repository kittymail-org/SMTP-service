package smtp

import (
	"github.com/emersion/go-smtp"
	"kittymail.org/imap-smtp/internal/api"
)

type SMTPSession struct {
	smtp.Session
	api *api.Client

	from string
	to   []string
}

func NewSMTPSession(api *api.Client) *SMTPSession {
	return &SMTPSession{api: api}
}
