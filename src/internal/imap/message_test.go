package imap

import (
	"net/http"
	"strings"
	"testing"

	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/testutil"
)

func TestIMAPAppend(t *testing.T) {
	testData := struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Mailbox int      `json:"mailbox_id"`
		Raw     []byte   `json:"raw"`
		Flags   []string `json:"flags"`
	}{"", []string{}, 1, []byte("To: test2@example.com \r\nThis is some test message"), []string{}}

	server := testutil.NewTestServer(t, http.StatusCreated, nil, testutil.RequestExpectation{
		Method: http.MethodPost,
		Path:   "/mail/create",
		Body:   testData,
	})

	client := api.NewAPIClient(server.URL)

	session := NewIMAPSession(client)
	session.Mailboxes = []Mailbox{{
		ID:   1,
		Name: "INBOX",
	}}
	session.User = &User{
		ID:   1,
		Name: testData.From,
	}

	message := strings.NewReader(string(testData.Raw))

	// TODO: implement append data
	_, err := session.Append("INBOX", message, nil)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
