package imap

import (
	"github.com/emersion/go-imap/v2/imapserver"
	"kittymail.org/imap-smtp/internal/api"
)

func NewIMAPServer(api *api.APIClient) *imapserver.Server {
	return imapserver.New(&imapserver.Options{
		NewSession: func(conn *imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			session := NewIMAPSession(api)

			return session, nil, nil
		},

		InsecureAuth: true,
	})
}
