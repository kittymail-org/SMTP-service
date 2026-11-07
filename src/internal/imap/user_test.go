package imap

import (
	"net/http"
	"testing"

	"github.com/emersion/go-imap/v2/imapserver"
	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/testutil"
)

func TestIMAPSuccessfulLogin(t *testing.T) {
	type TestData struct {
		ID       int    `json:"id"`
		Email    string `json:"email"`
		Password []byte `json:"password"`
	}
	testData := TestData{
		ID:       1,
		Email:    "testusername",
		Password: []byte("testpassword"),
	}

	server := testutil.NewTestServer(http.StatusOK, testData)
	defer server.Close()

	client := api.NewClient(server.URL)

	session := &IMAPSession{
		api: client,
	}

	err := session.Login(testData.Email, string(testData.Password))

	if err != nil {
		t.Errorf("Expected successful login, got error: %v", err)
	}

	if session.userID != uint(testData.ID) {
		t.Errorf("Expected user ID %d, got %d", testData.ID, session.userID)
	}
}

func TestIMAPWrongEmailLogin(t *testing.T) {
	type TestData struct {
		ID       int    `json:"id"`
		Email    string `json:"email"`
		Password []byte `json:"password"`
	}
	testData := TestData{
		ID:       1,
		Email:    "testusername",
		Password: []byte("testpassword"),
	}

	server := testutil.NewTestServer(http.StatusOK, testData)
	defer server.Close()

	client := api.NewClient(server.URL)

	session := &IMAPSession{
		api: client,
	}

	err := session.Login("wrong"+testData.Email, string(testData.Password))

	if err != imapserver.ErrAuthFailed {
		t.Errorf("Expected failed login, got error: %v", err)
	}
}

func TestIMAPWrongPasswordLogin(t *testing.T) {
	type TestData struct {
		ID       int    `json:"id"`
		Email    string `json:"email"`
		Password []byte `json:"password"`
	}
	testData := TestData{
		ID:       1,
		Email:    "testusername",
		Password: []byte("testpassword"),
	}

	server := testutil.NewTestServer(http.StatusOK, testData)
	defer server.Close()

	client := api.NewClient(server.URL)

	session := &IMAPSession{
		api: client,
	}

	err := session.Login(testData.Email, "wrong"+string(testData.Password))

	if err != imapserver.ErrAuthFailed {
		t.Errorf("Expected failed login error, got error: %v", err)
	}
}
