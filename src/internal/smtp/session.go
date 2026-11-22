package smtp

import (
	"github.com/emersion/go-smtp"
	"kittymail.org/imap-smtp/internal/api"
)

type SMTPSession struct {
	smtp.Session

	API *api.APIClient

	User *User

	From string
	To   []string
}

func NewSMTPSession(api *api.APIClient) *SMTPSession {
	return &SMTPSession{API: api, From: "", To: []string{}}
}