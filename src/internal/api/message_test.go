package api

import (
	"net/http"
	"testing"

	"kittymail.org/imap-smtp/internal/testutil"
)

func TestAPICreateMessage(t *testing.T) {
	testData := struct {
		From  string   `json:"from"`
		To    []string `json:"to"`
		Raw   []byte   `json:"raw"`
		Flags []string `json:"flags"`
	}{"test1", []string{"test2"}, []byte("This is some test message"), nil}

	server := testutil.NewTestServer(t, http.StatusCreated, nil, testutil.RequestExpectation{
		Method: http.MethodPost,
		Path:   "/mail/create-by-adress",
		Body:   testData,
	})

	client := NewAPIClient(server.URL)

	err := client.CreateMessage(testData.From, testData.To, testData.Raw, testData.Flags, nil)

	if err != nil {
		t.Fatalf("Expect no response, got %v", err)
	}
}

func TestAPICreateMessageWithMailbox(t *testing.T) {
	testData := struct {
		From    string   `json:"from"`
		Mailbox int      `json:"mailbox_id"`
		To      []string `json:"to"`
		Raw     []byte   `json:"raw"`
		Flags   []string `json:"flags"`
	}{"test1", 1, []string{"test2"}, []byte("This is some test message"), nil}

	server := testutil.NewTestServer(t, http.StatusCreated, nil, testutil.RequestExpectation{
		Method: http.MethodPost,
		Path:   "/mail/create",
		Body:   testData,
	})

	client := NewAPIClient(server.URL)

	_, _, err := client.CreateMessageWithMailbox(testData.From, testData.Mailbox, testData.To, testData.Raw, testData.Flags)

	if err != nil {
		t.Fatalf("Expected no response, got %v", err)
	}
}
