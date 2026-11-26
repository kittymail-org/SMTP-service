package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"
)

type Message struct {
	ID          uint32     `json:"id"`
	UID         uint32     `json:"uid"`
	From        string     `json:"from"`
	To          []string   `json:"to"`
	Flags       []string   `json:"flags"`
	Raw         []byte     `json:"raw"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	CreatedAt   *time.Time `json:"created_at"`
}

func (c *APIClient) CreateMessage(from string, to []string, raw []byte, flags []string, scheduledAt *time.Time) error {
	req := struct {
		From  string   `json:"from"`
		To    []string `json:"to"`
		Raw   []byte   `json:"raw"`
		Flags []string `json:"flags"`
	}{from, to, raw, flags}

	statusCode, err := c.DoRequest(http.MethodPost, "/mail/create-by-adress", nil, req, nil)

	if err != nil {
		log.Printf("Create Message (Adress) API request failed: %v", err)
		return err
	}
	if statusCode != http.StatusCreated {
		log.Printf("Create Message (Adress) API returned unexpected status: %v", statusCode)
		return errors.New("Create Message (Adress) API returned unexpected status")
	}

	return nil
}

func (c *APIClient) CreateMessageWithMailbox(from string, mailbox int, to []string, raw []byte, flags []string) (int, int, error) {
	req := struct {
		From    string   `json:"from"`
		Mailbox int      `json:"mailbox_id"`
		To      []string `json:"to"`
		Raw     []byte   `json:"raw"`
		Flags   []string `json:"flags"`
	}{from, mailbox, to, raw, flags}

	var resp struct {
		MailboxID int `json:"mailbox_id"`
		UID       int `json:"uid"`
	}

	statusCode, err := c.DoRequest(http.MethodPost, "/mail/create", nil, req, &resp)

	if err != nil {
		log.Printf("Create Message (Mailbox) API request failed: %v", err)
		return -1, -1, err
	}
	if statusCode != http.StatusCreated {
		if statusCode == http.StatusNotFound {
			return -1, -1, errors.New("Mailbox with that ID not found")
		}

		log.Printf("Create Message (Mailbox) API returned unexpected status: %v", statusCode)
		return -1, -1, errors.New("Create Message (Mailbox) API returned unexpected status")
	}

	return resp.UID, resp.MailboxID, nil
}

func (c *APIClient) SetMessageFlags(messageID int, mailboxID int, flags []string) error {
	req := struct {
		Flags     []string `json:"flags"`
		MailID    int      `json:"mail_id"`
		MailboxID int      `json:"mailbox_id"`
	}{flags, messageID, mailboxID}
	statusCode, err := c.DoRequest(http.MethodPatch, "/mail/set-flags", nil, req, nil)

	if err != nil {
		log.Printf("Set Message Flags API request failed: %v", err)
		return err
	}

	if statusCode != http.StatusAccepted {
		if statusCode == http.StatusNotFound {
			return errors.New("Message or Mailbox with that ID not found")
		}

		log.Printf("Set Message Flags API returned unexpected status: %v", statusCode)
		return errors.New("Set Message Flags API returned unexpected status")
	}

	return nil
}

func (c *APIClient) GetMessages(userID int, mailbox int, offset int, limit int) ([]Message, error) {
	var resp []Message

	statusCode, err := c.DoRequest(http.MethodGet, "/mail/list/"+strconv.Itoa(mailbox)+"/"+strconv.Itoa(offset)+"/"+strconv.Itoa(limit), nil, nil, &resp)

	if err != nil {
		log.Printf("Get Messages API request failed: %v", err)
		return nil, err
	}

	if statusCode != http.StatusOK {
		if statusCode == http.StatusNotFound {
			return nil, errors.New("Mailbox with that ID not found")
		}

		log.Printf("Get Messages API returned unexpected status: %v", statusCode)
		return nil, errors.New("Get Messages API returned unexpected status")
	}

	return resp, nil
}

func (c *APIClient) GetScheduledMessages(limit int) ([]Message, error) {
	var resp []Message
	statusCode, err := c.DoRequest(http.MethodGet, "/mail/scheduled-mails/"+strconv.Itoa(limit), nil, nil, &resp)

	if err != nil {
		log.Printf("Get Scheduled Messages API request failed: %v", err)
		return nil, err
	}

	if statusCode != http.StatusOK {
		log.Printf("Get Scheduled Messages API returned unexpected status: %v", statusCode)
		return nil, errors.New("Get Scheduled Messages API returned unexpected status")
	}

	return resp, nil
}

func (c *APIClient) CopyMessage(messageID int, sourceMailboxID int, recieverMailboxID int) error {
	req := struct {
		MessageID  int `json:"mail_id"`
		SourceID   int `json:"current_mailbox_id"`
		RecieverID int `json:"reciving_mailbox_id"`
	}{messageID, sourceMailboxID, recieverMailboxID}

	statusCode, err := c.DoRequest(http.MethodPost, "/mailbox/copy-mail", nil, req, nil)

	if err != nil {
		log.Printf("Copy Message API request failed: %v", err)
		return err
	}

	if statusCode != http.StatusCreated {
		if statusCode == http.StatusNotFound {
			return errors.New("Message or Mailbox with that ID not found")
		}

		log.Printf("Copy Message API returned unexpected status: %v", statusCode)
		return errors.New("Copy Message API returned unexpected status")
	}

	return nil
}

func (c *APIClient) DeleteMessage(messageID int) error {
	statusCode, err := c.DoRequest(http.MethodDelete, "/mail/delete/"+strconv.Itoa(messageID), nil, nil, nil)

	if err != nil {
		log.Printf("Delete Message API request failed: %v", err)
		return err
	}

	if statusCode != http.StatusAccepted {
		if statusCode == http.StatusNotFound {
			return nil
		}

		log.Printf("Delete Message API returned unexpected status: %v", statusCode)
		return errors.New("Delete Message API returned unexpected status")
	}

	return nil
}
