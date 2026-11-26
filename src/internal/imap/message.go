package imap

import (
	"errors"
	"io"
	"log"

	"github.com/emersion/go-imap/v2"
	"kittymail.org/imap-smtp/internal/api"
)

func (s *IMAPSession) resetMessageCache() {
	s.messageCache = nil
	s.loadedPages = make(map[int]bool)
	s.cachedMailboxID = 0
}

func (s *IMAPSession) initMessageCache() error {
	if s.SelectedMailbox == nil {
		return errors.New("No mailbox selected")
	}

	if s.cachedMailboxID == s.SelectedMailbox.ID {
		return nil
	}

	s.cachedMailboxID = s.SelectedMailbox.ID
	s.messageCache = make([]api.Message, int(s.SelectedMailbox.Messages))
	s.loadedPages = make(map[int]bool)

	return nil
}

func (s *IMAPSession) loadMessagePage(page int) error {
	if err := s.initMessageCache(); err != nil {
		return err
	}

	if s.loadedPages[page] {
		return nil
	}

	offset := page * messagePageSize

	if offset >= len(s.messageCache) {
		return nil
	}

	limit := min(messagePageSize, len(s.messageCache)-offset)

	messages, err := s.API.GetMessages(
		int(s.User.ID),
		int(s.SelectedMailbox.ID),
		offset,
		limit,
	)

	if err != nil {
		return err
	}

	copy(s.messageCache[offset:], messages)

	s.loadedPages[page] = true

	return nil
}

func (s *IMAPSession) loadThroughSeqNum(seqNum uint32) error {
	if err := s.initMessageCache(); err != nil {
		return err
	}

	if seqNum == 0 {
		return nil
	}

	maxSeq := uint32(len(s.messageCache))

	if seqNum > maxSeq {
		seqNum = maxSeq
	}

	if seqNum == 0 {
		return nil
	}

	lastPage := int(seqNum-1) / messagePageSize

	for page := 0; page <= lastPage; page++ {
		if err := s.loadMessagePage(page); err != nil {
			return err
		}
	}

	return nil
}

func (s *IMAPSession) loadAllMessages() error {
	if err := s.initMessageCache(); err != nil {
		return err
	}

	total := len(s.messageCache)
	pages := (total + messagePageSize - 1) / messagePageSize

	for page := range pages {
		if err := s.loadMessagePage(page); err != nil {
			return err
		}
	}

	return nil
}

func (s *IMAPSession) loadForNumSet(numSet imap.NumSet) error {
	switch set := numSet.(type) {
	case imap.SeqSet:
		if err := s.initMessageCache(); err != nil {
			return err
		}

		var maxSeq uint32

		for seq := uint32(1); seq <= uint32(len(s.messageCache)); seq++ {
			if set.Contains(seq) {
				maxSeq = seq
			}
		}

		return s.loadThroughSeqNum(maxSeq)

	case imap.UIDSet:
		return s.loadAllMessages()
	}

	return nil
}

func (s *IMAPSession) messageMatchesNumSet(
	numSet imap.NumSet,
	seqNum uint32,
	uid uint32,
) bool {
	switch set := numSet.(type) {
	case imap.SeqSet:
		return set.Contains(seqNum)

	case imap.UIDSet:
		return set.Contains(imap.UID(uid))
	}

	return false
}

func (s *IMAPSession) Append(mailbox string, r imap.LiteralReader, options *imap.AppendOptions) (*imap.AppendData, error) {
	err := s.fetchUserMailboxes()
	if err != nil {
		return nil, err
	}

	var mailboxID uint32
	for _, m := range s.Mailboxes {
		if m.Name == mailbox {
			mailboxID = m.ID
		}
	}

	if mailboxID == 0 {
		return nil, &imap.Error{
			Type: imap.StatusResponseTypeNo,
			Code: imap.ResponseCodeTryCreate,
			Text: "Mailbox does not exist",
		}
	}

	raw, err := io.ReadAll(r)
	if err != nil {
		log.Printf("Append command failed")
		return nil, err
	}

	UID, MailboxID, err := s.API.CreateMessageWithMailbox(s.User.Name, int(mailboxID), []string{}, raw, []string{})

	if err != nil {
		log.Printf("Append command failed")
		return nil, err
	}

	return &imap.AppendData{UID: imap.UID(UID), UIDValidity: uint32(MailboxID)}, nil
}
