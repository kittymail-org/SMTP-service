package api

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"net/url"
)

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
