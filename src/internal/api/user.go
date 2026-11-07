package api

import (
	"bytes"
	"log"
	"net/http"
	"net/url"
)

func (c *Client) Login(username string, password []byte) int {
	var resp struct {
		ID       int    `json:"id"`
		Email    string `json:"email"`
		Password []byte `json:"password"`
	}

	params := url.Values{}
	params.Set("Email", username)

	statusCode, err := c.DoRequest(http.MethodGet, "/user/get", params, nil, &resp)

	if err != nil {
		log.Printf("Authentication API request failed: %v", err)
		return -1
	}

	if statusCode != http.StatusOK {
		log.Printf("Authentication API returned unexpected status: %d", statusCode)
		return -1
	}

	if username != resp.Email || !bytes.Equal(password, resp.Password) {
		return -1
	}

	return resp.ID
}
