package api

import (
	"errors"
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
