package smtp

import (
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
)

type User struct {
	ID   int
	Name string
}

func (s *SMTPSession) AuthMechanisms() []string {
	return []string{sasl.Plain}
}

func (s *SMTPSession) Auth(mech string) (sasl.Server, error) {
	switch mech {
	case sasl.Plain:
		return sasl.NewPlainServer(func(identity, username, password string) error {
			userID, err := s.API.Login(username, []byte(password))

			if err != nil {
				return err
			}

			if userID == -1 {
				return smtp.ErrAuthFailed
			}

			s.User = &User{
				ID:   userID,
				Name: username,
			}

			return nil
		}), nil
	default:
		return nil, smtp.ErrAuthUnknownMechanism
	}
}

func (s *SMTPSession) Logout() error {
	s.User = nil
	return nil
}
