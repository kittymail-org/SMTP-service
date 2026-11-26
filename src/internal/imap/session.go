package imap

import (
	"kittymail.org/imap-smtp/internal/api"

	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

type IMAPSession struct {
	*imapmemserver.UserSession

	API *api.APIClient

	User            *User
	Mailboxes       []Mailbox
	SelectedMailbox *Mailbox

	messageCache    []api.Message
	loadedPages     map[int]bool
	cachedMailboxID uint32
}

const messagePageSize = 30

func NewIMAPSession(api *api.APIClient) *IMAPSession {
	return &IMAPSession{API: api}
}

func (s *IMAPSession) Noop() error {
	return nil
}

func (s *IMAPSession) Close() error {
	return nil
}
