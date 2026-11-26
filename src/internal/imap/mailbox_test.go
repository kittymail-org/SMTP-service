package imap

import (
	"net/http"
	"testing"

	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/testutil"
)

func TestIMAPCreate(t *testing.T) {
	testData := struct {
		Owner uint   `json:"ownerId"`
		Name  string `json:"name"`
	}{1, "Test"}

	server := testutil.NewTestServer(t, http.StatusCreated, nil, testutil.RequestExpectation{
		Method: http.MethodPost,
		Path:   "/mailbox/create",
		Body:   testData,
	})

	client := api.NewAPIClient(server.URL)

	session := NewIMAPSession(client)
	session.User = &User{ID: testData.Owner}

	err := session.Create(testData.Name, nil)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestIMAPRename(t *testing.T) {
	testData := struct {
		ID   uint   `json:"mailbox_id"`
		Name string `json:"name"`
	}{1, "Test"}

	server := testutil.NewTestServer(t, http.StatusCreated, nil, testutil.RequestExpectation{
		Method: http.MethodPatch,
		Path:   "/mailbox/set-name",
		Body:   testData,
	})

	client := api.NewAPIClient(server.URL)

	session := NewIMAPSession(client)
	session.Mailboxes = []Mailbox{{ID: uint32(testData.ID), Delimeter: '/', Name: "old" + testData.Name}}

	err := session.Rename("old"+testData.Name, testData.Name, nil)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
