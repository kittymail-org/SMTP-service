package smtp

import (
	"log"
	"time"
	"strconv"

	"github.com/emersion/go-smtp"

	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/env"
)

type SMTPBackend struct {
	API *api.APIClient
}

func NewSMTPServer(api *api.APIClient) *smtp.Server {
	backend := &SMTPBackend{API: api}
	server := smtp.NewServer(backend)

	server.Addr = env.Get("SMTP_ADDRESS", "127.0.0.1:1025")
	server.Domain = env.Get("SMTP_DOMAIN", "localhost")
	server.MaxMessageBytes = 10 * 1024 * 1024
	server.MaxRecipients = 50
	server.AllowInsecureAuth = true

	return server
}

func (b *SMTPBackend) NewSession(c *smtp.Conn) (smtp.Session, error) {
	return NewSMTPSession(b.API), nil
}
