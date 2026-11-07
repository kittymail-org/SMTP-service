package smtp

import (
	"github.com/emersion/go-smtp"

	"kittymail.org/imap-smtp/internal/api"
)

type SMTPBackend struct {
	api *api.Client
}

func NewSMTPServer(api *api.Client) *smtp.Server {
	backend := &SMTPBackend{api: api}
	server := smtp.NewServer(backend)

	server.Addr = "127.0.0.1:1025"
	server.Domain = "localhost"
	server.MaxMessageBytes = 10 * 1024 * 1024
	server.MaxRecipients = 50

	return server
}

func (b *SMTPBackend) NewSession(c *smtp.Conn) (smtp.Session, error) {
	return NewSMTPSession(b.api), nil
}
