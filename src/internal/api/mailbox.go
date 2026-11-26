package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
)

type Mailbox struct {
	ID   uint32
	Name string

	Delimeter rune
	Flags     []string

	Messages uint32

	UIDNext uint32
}

func (c *APIClient) CreateMailbox(userID uint, mailbox string) error {
	req := struct {
		Owner uint   `json:"owner_id"`
		Name  string `json:"name"`
	}{Owner: userID, Name: mailbox}

	statusCode, err := c.DoRequest(http.MethodPost, "/mailbox/create", nil, req, nil)

	if err != nil {
		return err
	}

	if statusCode != http.StatusCreated {
		return errors.New("Unexpected status code")
	}

	return nil
}

func (c *APIClient) RenameMailbox(mailboxID uint, newName string) error {
	req := struct {
		Mailbox uint   `json:"mailbox_id"`
		Name    string `json:"name"`
	}{mailboxID, newName}

	statusCode, err := c.DoRequest(http.MethodPatch, "/mailbox/set-name", nil, req, nil)

	if err != nil {
		log.Printf("Rename Mailbox API request failed: %v", err)
		return err
	}

	if statusCode != http.StatusCreated {
		log.Printf("Rename Mailbox API returned unexpected status: %v", statusCode)
		return errors.New("Rename Mailbox API returned unexpected status")
	}

	return nil
}

func (c *APIClient) GetMailboxes(userID int) ([]Mailbox, error) {
	var resp []struct {
		ID       uint32   `json:"id"`
		Owner    uint32   `json:"owner_id"`
		Name     string   `json:"name"`
		Messages uint32   `json:"num_of_mails"`
		Flags    []string `json:"flags"`
		UIDNext  uint32   `json:"uidnext"`
	}

	statusCode, err := c.DoRequest(http.MethodGet, "/mailbox/list/"+strconv.Itoa(userID), nil, nil, &resp)

	if err != nil {
		log.Printf("Get Mailboxes API request failed: %v", err)
		return nil, err
	}

	if statusCode != http.StatusOK {
		log.Printf("Get Mailboxes API returned unexpected status: %v", statusCode)
		return nil, errors.New("Get Mailboxes API returned unexpected status")
	}

	result := []Mailbox{}

	for _, m := range resp {
		result = append(result, Mailbox{m.ID, m.Name, '/', m.Flags, m.Messages, m.UIDNext})
	}

	return result, nil
}

func (c *APIClient) DeleteMailbox(mailbox uint) error {
	statusCode, err := c.DoRequest(http.MethodDelete, "/mailbox/delete/"+strconv.Itoa(int(mailbox)), nil, nil, nil)

	if err != nil {
		log.Printf("Delete Mailbox API request failed: %v", err)
		return err
	}

	if statusCode != http.StatusAccepted {
		log.Printf("Delete Mailbox API returned unexpected status: %v", statusCode)
		return errors.New("Delete Mailbox API returned unexpected status")
	}

	return nil
}
