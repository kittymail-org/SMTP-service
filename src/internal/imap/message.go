package imap

import (
	"errors"
	"io"
	"log"
	"slices"
	"strings"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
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

func (s *IMAPSession) Fetch(
	w *imapserver.FetchWriter,
	numSet imap.NumSet,
	options *imap.FetchOptions,
) error {
	if s.SelectedMailbox == nil {
		return &imap.Error{
			Type: imap.StatusResponseTypeBad,
			Code: imap.ResponseCodeNonExistent,
			Text: "No mailbox selected",
		}
	}

	if err := s.loadForNumSet(numSet); err != nil {
		log.Printf("Fetch command failed: %v", err)
		return err
	}

	for i, msg := range s.messageCache {
		seqNum := uint32(i + 1)

		if !s.messageMatchesNumSet(numSet, seqNum, msg.UID) {
			continue
		}

		resp := w.CreateMessage(seqNum)

		if options.UID {
			resp.WriteUID(imap.UID(msg.UID))
		}

		if options.Flags {
			flags := make([]imap.Flag, len(msg.Flags))

			for i, flag := range msg.Flags {
				flags[i] = imap.Flag(flag)
			}

			resp.WriteFlags(flags)
		}

		if options.RFC822Size {
			resp.WriteRFC822Size(int64(len(msg.Raw)))
		}

		if options.InternalDate && msg.CreatedAt != nil {
			resp.WriteInternalDate(*msg.CreatedAt)
		}

		for _, section := range options.BodySection {
			if len(section.Part) == 0 &&
				section.Specifier == imap.PartSpecifierNone &&
				section.Partial == nil {

				bodyWriter := resp.WriteBodySection(
					section,
					int64(len(msg.Raw)),
				)

				if _, err := bodyWriter.Write(msg.Raw); err != nil {
					bodyWriter.Close()
					return err
				}

				if err := bodyWriter.Close(); err != nil {
					return err
				}
			}
		}

		if err := resp.Close(); err != nil {
			return err
		}
	}

	return nil
}

func (s *IMAPSession) Store(w *imapserver.FetchWriter, numSet imap.NumSet, flags *imap.StoreFlags, options *imap.StoreOptions) error {
	if s.SelectedMailbox == nil {
		return &imap.Error{
			Type: imap.StatusResponseTypeBad,
			Code: imap.ResponseCodeNonExistent,
			Text: "No mailbox selected",
		}
	}

	if err := s.loadForNumSet(numSet); err != nil {
		log.Printf("Store command failed: %v", err)
		return err
	}

	for i := range s.messageCache {
		msg := &s.messageCache[i]
		seqNum := uint32(i + 1)

		if !s.messageMatchesNumSet(numSet, seqNum, msg.UID) {
			continue
		}

		var newFlags []string

		switch flags.Op {
		case imap.StoreFlagsSet:
			for _, flag := range flags.Flags {
				flagStr := string(flag)

				if !slices.Contains(newFlags, flagStr) {
					newFlags = append(newFlags, flagStr)
				}
			}

		case imap.StoreFlagsAdd:
			newFlags = append(newFlags, msg.Flags...)

			for _, flag := range flags.Flags {
				flagStr := string(flag)

				if !slices.Contains(newFlags, flagStr) {
					newFlags = append(newFlags, flagStr)
				}
			}

		case imap.StoreFlagsDel:
			for _, existing := range msg.Flags {
				remove := false

				for _, flag := range flags.Flags {
					if existing == string(flag) {
						remove = true
						break
					}
				}

				if !remove {
					newFlags = append(newFlags, existing)
				}
			}
		}

		if err := s.API.SetMessageFlags(
			int(msg.ID),
			int(s.SelectedMailbox.ID),
			newFlags,
		); err != nil {
			log.Printf("Failed to update flags for message %d: %v", msg.ID, err)
			return err
		}

		msg.Flags = newFlags
	}

	return nil
}

func matchesSeqNum(sets []imap.SeqSet, seqNum uint32) bool {
	if len(sets) == 0 {
		return true
	}

	for _, set := range sets {
		if set.Contains(seqNum) {
			return true
		}
	}

	return false
}

func matchesUID(sets []imap.UIDSet, uid uint32) bool {
	if len(sets) == 0 {
		return true
	}

	for _, set := range sets {
		if set.Contains(imap.UID(uid)) {
			return true
		}
	}

	return false
}

func (s *IMAPSession) Search(kind imapserver.NumKind, criteria *imap.SearchCriteria, options *imap.SearchOptions) (*imap.SearchData, error) {
	if s.SelectedMailbox == nil {
		return nil, &imap.Error{
			Type: imap.StatusResponseTypeBad,
			Code: imap.ResponseCodeNonExistent,
			Text: "No mailbox selected",
		}
	}

	if err := s.loadAllMessages(); err != nil {
		log.Printf("Search command failed: %v", err)
		return nil, err
	}

	result := &imap.SearchData{}
	var matched imap.SeqSet

	for i, msg := range s.messageCache {
		seqNum := uint32(i + 1)
		matches := true

		if !matchesSeqNum(criteria.SeqNum, seqNum) {
			matches = false
		}

		if !matchesUID(criteria.UID, msg.UID) {
			matches = false
		}

		for _, flag := range criteria.Flag {
			if !slices.Contains(msg.Flags, string(flag)) {
				matches = false
				break
			}
		}

		for _, flag := range criteria.NotFlag {
			if slices.Contains(msg.Flags, string(flag)) {
				matches = false
				break
			}
		}

		if msg.CreatedAt != nil {
			if !criteria.Since.IsZero() &&
				msg.CreatedAt.Before(criteria.Since) {
				matches = false
			}

			if !criteria.Before.IsZero() &&
				!msg.CreatedAt.Before(criteria.Before) {
				matches = false
			}
		}

		size := int64(len(msg.Raw))

		if criteria.Larger > 0 && size <= criteria.Larger {
			matches = false
		}

		if criteria.Smaller > 0 && size >= criteria.Smaller {
			matches = false
		}

		raw := strings.ToLower(string(msg.Raw))

		for _, keyword := range criteria.Body {
			if !strings.Contains(raw, strings.ToLower(keyword)) {
				matches = false
				break
			}
		}

		for _, keyword := range criteria.Text {
			if !strings.Contains(raw, strings.ToLower(keyword)) {
				matches = false
				break
			}
		}

		if !matches {
			continue
		}

		if kind == imapserver.NumKindUID {
			matched.AddNum(msg.UID)
		} else {
			matched.AddNum(seqNum)
		}
	}

	result.All = matched

	return result, nil
}

func (s *IMAPSession) Copy(
	numSet imap.NumSet,
	dest string,
) (*imap.CopyData, error) {
	if s.SelectedMailbox == nil {
		return nil, &imap.Error{
			Type: imap.StatusResponseTypeBad,
			Code: imap.ResponseCodeNonExistent,
			Text: "No mailbox selected",
		}
	}

	if err := s.loadForNumSet(numSet); err != nil {
		return nil, err
	}

	var destMailbox *Mailbox

	for i := range s.Mailboxes {
		if s.Mailboxes[i].Name == dest {
			destMailbox = &s.Mailboxes[i]
			break
		}
	}

	if destMailbox == nil {
		return nil, &imap.Error{
			Type: imap.StatusResponseTypeNo,
			Code: imap.ResponseCodeTryCreate,
			Text: "Destination mailbox does not exist",
		}
	}

	var sourceUIDs imap.UIDSet
	var destUIDs imap.UIDSet

	for i := range s.messageCache {
		msg := &s.messageCache[i]
		seqNum := uint32(i + 1)

		if !s.messageMatchesNumSet(numSet, seqNum, msg.UID) {
			continue
		}

		newUID, _, err := s.API.CreateMessageWithMailbox(
			s.User.Name,
			int(destMailbox.ID),
			msg.To,
			msg.Raw,
			msg.Flags,
		)

		if err != nil {
			log.Printf("Copy failed for message %d: %v", msg.ID, err)
			return nil, err
		}

		sourceUIDs.AddNum(imap.UID(msg.UID))
		destUIDs.AddNum(imap.UID(newUID))
	}

	if destMailbox.ID == s.SelectedMailbox.ID {
		s.resetMessageCache()
	}

	return &imap.CopyData{
		UIDValidity: destMailbox.ID,
		SourceUIDs:  sourceUIDs,
		DestUIDs:    destUIDs,
	}, nil
}

func (s *IMAPSession) Expunge(w *imapserver.ExpungeWriter, numSet *imap.UIDSet) error {
	if s.SelectedMailbox == nil {
		return &imap.Error{
			Type: imap.StatusResponseTypeBad,
			Code: imap.ResponseCodeNonExistent,
			Text: "No mailbox selected",
		}
	}

	if err := s.loadAllMessages(); err != nil {
		return err
	}

	deleted := 0

	for i := 0; i < len(s.messageCache); i++ {
		msg := s.messageCache[i]

		if !slices.Contains(msg.Flags, `\Deleted`) {
			continue
		}

		if numSet != nil && !numSet.Contains(imap.UID(msg.UID)) {
			continue
		}

		if err := s.API.DeleteMessage(int(msg.ID)); err != nil {
			log.Printf("Failed to expunge message %d: %v", msg.ID, err)

			s.resetMessageCache()
			return err
		}

		seqNum := uint32(i + 1 - deleted)

		if err := w.WriteExpunge(seqNum); err != nil {
			s.resetMessageCache()
			return err
		}

		deleted++
	}

	if deleted == 0 {
		return nil
	}

	s.SelectedMailbox.Messages -= uint32(deleted)
	s.resetMessageCache()

	return nil
}
