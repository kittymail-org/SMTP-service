package imap

import (
	"log"

	"github.com/emersion/go-imap/v2/imapserver"
)

type User struct {
	ID       uint
	Name     string
}

func (s *IMAPSession) Login(username string, password string) error {
	userID, err := s.API.Login(username, []byte(password))

	if err != nil {
		return err
	}

	if userID == -1 {
		log.Println("IMAP login failed")
		return imapserver.ErrAuthFailed
	}

	s.User = &User{
		ID:       uint(userID),
		Name:     username,
	}

	return nil
}
