package imap

import (
	"kittymail.org/imap-smtp/internal/api"

	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

type IMAPSession struct {
	*imapmemserver.UserSession

	api *api.Client

	userID          uint
	selectedMailbox string
}

func NewIMAPSession(api *api.Client) *IMAPSession {
	return &IMAPSession{api: api}
}
