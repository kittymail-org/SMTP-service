package imap

import (
	"log"

	"github.com/emersion/go-imap/v2/imapserver"
)

func (s *IMAPSession) Login(username string, password string) error {
	userID := s.api.Login(username, []byte(password))
	if userID == -1 {
		log.Println("IMAP login failed")
		return imapserver.ErrAuthFailed
	}

	s.userID = uint(userID)

	return nil
}
