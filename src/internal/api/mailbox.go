package api

import (
	"errors"
	"log"
	"net/http"
)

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
