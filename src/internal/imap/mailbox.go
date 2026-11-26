package imap

import (
	"log"
	"reflect"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"kittymail.org/imap-smtp/internal/api"
)

type Mailbox struct {
	ID   uint32
	Name string

	Delimeter  rune
	Attributes []string

	Messages     uint32
	Recent       uint32
	Unseen       uint32
	UnseenSeqNum uint32

	UIDNext uint32
}

func APIMailboxToIMAPMailbox(from api.Mailbox) Mailbox {
	return Mailbox{
		ID:   from.ID,
		Name: from.Name,

		Delimeter:  from.Delimeter,
		Attributes: from.Flags,

		Messages:     from.Messages,
		Recent:       0,
		Unseen:       0,
		UnseenSeqNum: 0,

		UIDNext: from.UIDNext,
	}
}

func (s *IMAPSession) fetchUserMailboxes() error {
	if reflect.DeepEqual(s.Mailboxes, []Mailbox{}) {
		if s.User == nil {
			return &imap.Error{
				Type: imap.StatusResponseTypePreAuth,
				Code: imap.ResponseCodeAuthenticationFailed,
				Text: "User is not authenticated",
			}
		}
		mailboxes, err := s.API.GetMailboxes(int(s.User.ID))

		if err != nil {
			log.Printf("Fetching mailboxes failed")
			return err
		}

		s.Mailboxes = make([]Mailbox, len(mailboxes))
		for i, m := range mailboxes {
			s.Mailboxes[i] = APIMailboxToIMAPMailbox(m)
		}
	}

	return nil
}

func (s *IMAPSession) Create(mailbox string, options *imap.CreateOptions) error {
	// TODO: implement create options
	if s.User == nil {
		return &imap.Error{
			Type: imap.StatusResponseTypePreAuth,
			Code: imap.ResponseCodeAuthenticationFailed,
			Text: "User is not authenticated",
		}
	}

	err := s.API.CreateMailbox(s.User.ID, mailbox)

	if err != nil {
		log.Printf("Create command failed")
		return err
	}

	err = s.fetchUserMailboxes()

	if err != nil {
		log.Printf("Fetching user mailboxes in Create command failed")
		return err
	}

	return nil
}

func (s *IMAPSession) Rename(mailbox string, newName string, options *imap.RenameOptions) error {
	var selectedMailbox *Mailbox
	selectedMailbox = nil

	if reflect.DeepEqual(s.Mailboxes, []Mailbox{}) {
		err := s.fetchUserMailboxes()
		if err != nil {
			return err
		}
	}

	for _, m := range s.Mailboxes {
		if m.Name == mailbox {
			selectedMailbox = &m
			break
		}
	}

	if selectedMailbox == nil {
		return &imap.Error{
			Type: imap.StatusResponseTypeBad,
			Code: imap.ResponseCodeCannot,
			Text: "Mailbox of that name not found",
		}
	}

	err := s.API.RenameMailbox(uint(selectedMailbox.ID), newName)

	if err != nil {
		return err
	}

	return nil
}

func (s *IMAPSession) List(
	w *imapserver.ListWriter,
	ref string,
	patterns []string,
	options *imap.ListOptions,
) error {
	if s.User == nil {
		return &imap.Error{
			Type: imap.StatusResponseTypePreAuth,
			Code: imap.ResponseCodeAuthenticationFailed,
			Text: "User is not authenticated",
		}
	}

	mailboxes, err := s.API.GetMailboxes(int(s.User.ID))

	if err != nil {
		log.Printf("List command failed")
		return err
	}

	s.Mailboxes = make([]Mailbox, len(mailboxes))
	for i, m := range mailboxes {
		s.Mailboxes[i] = APIMailboxToIMAPMailbox(m)
	}

	// TODO: Use list options
	for _, mailbox := range s.Mailboxes {
		matched := false
		for _, pattern := range patterns {
			if imapserver.MatchList(mailbox.Name, '/', ref, pattern) {
				matched = true
				break
			}
		}

		if !matched {
			continue
		}

		err := w.WriteList(&imap.ListData{
			Mailbox: mailbox.Name,
			Delim:   mailbox.Delimeter,
			// TODO: Convert mailbox attributes from string
			Attrs: []imap.MailboxAttr{},
		})

		if err != nil {
			log.Printf("Writing to list writer failed in list command")
			return err
		}
	}

	return nil
}

func (s *IMAPSession) Status(mailbox string, options *imap.StatusOptions) (*imap.StatusData, error) {
	if reflect.DeepEqual(s.Mailboxes, []Mailbox{}) {
		err := s.fetchUserMailboxes()
		if err != nil {
			return nil, err
		}
	}

	for _, m := range s.Mailboxes {
		if m.Name == mailbox {
			resp := imap.StatusData{Mailbox: m.Name}

			if options.NumMessages {
				resp.NumMessages = &m.Messages
			}
			if options.NumRecent {
				resp.NumRecent = &m.Recent
			}
			if options.NumUnseen {
				resp.NumUnseen = &m.Unseen
			}

			return &resp, nil
		}
	}

	return nil, &imap.Error{
		Type: imap.StatusResponseTypeBad,
		Code: imap.ResponseCodeNonExistent,
		Text: "Mailbox with that name not found",
	}
}

func (s *IMAPSession) Select(mailbox string, options *imap.SelectOptions) (*imap.SelectData, error) {
	s.resetMessageCache()
	if reflect.DeepEqual(s.Mailboxes, []Mailbox{}) {
		err := s.fetchUserMailboxes()
		if err != nil {
			return nil, err
		}
	}

	for i, m := range s.Mailboxes {
		if m.Name == mailbox {
			s.SelectedMailbox = &s.Mailboxes[i]
			break
		}
	}

	if s.SelectedMailbox == nil {
		return nil, &imap.Error{
			Type: imap.StatusResponseTypeBad,
			Code: imap.ResponseCodeNonExistent,
			Text: "Mailbox of that name not found",
		}
	}

	return &imap.SelectData{
		Flags:          []imap.Flag{},
		PermanentFlags: []imap.Flag{},

		NumMessages: s.SelectedMailbox.Messages,
		UIDNext:     imap.UID(s.SelectedMailbox.UIDNext),
		UIDValidity: s.SelectedMailbox.ID,
	}, nil
}

func (s *IMAPSession) Unselect() error {
	s.SelectedMailbox = nil
	return nil
}

func (s *IMAPSession) Delete(mailbox string) error {
	if reflect.DeepEqual(s.Mailboxes, []Mailbox{}) {
		err := s.fetchUserMailboxes()
		if err != nil {
			return err
		}
	}

	for _, m := range s.Mailboxes {
		if m.Name == mailbox {
			err := s.API.DeleteMailbox(uint(m.ID))
			if err != nil {
				return err
			}

			break
		}
	}

	return nil
}
