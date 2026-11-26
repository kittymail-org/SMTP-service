package api

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
)

func (c *APIClient) Register(username string, password []byte) error {
	req := struct {
		Name     string `json:"name"`
		Password []byte `json:"password"`
	}{username, password}

	statusCode, err := c.DoRequest(http.MethodPost, "/user/register/", nil, req, nil)

	if err != nil {
		return err
	}

	if statusCode != http.StatusCreated {
		return errors.New("Register API returned unexpected status")
	}

	return nil
}

func (c *APIClient) Login(username string, password []byte) (int, error) {
	var resp struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Password []byte `json:"password"`
	}

	params := url.Values{}
	params.Set("Name", username)

	statusCode, err := c.DoRequest(http.MethodGet, "/user/get", params, nil, &resp)

	if err != nil {
		log.Printf("Authentication API request failed: %v", err)
		return -1, err
	}

	if statusCode != http.StatusOK {
		log.Printf("Authentication API returned unexpected status: %d", statusCode)
		return -1, errors.New("Authentication API returned unexpected status")
	}

	if username != resp.Name || !bytes.Equal(password, resp.Password) {
		return -1, nil
	}

	return resp.ID, nil
}

func (c *APIClient) DeleteUser(userID int) error {
	statusCode, err := c.DoRequest(http.MethodDelete, "/user/delete/"+strconv.Itoa(userID), nil, nil, nil)

	if err != nil {
		return err
	}

	if statusCode != http.StatusAccepted {
		return errors.New("Register API returned unexpected status")
	}

	return nil
}
