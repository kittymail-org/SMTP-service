package api

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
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

func TestAPISetMessageFlags(t *testing.T) {
	testData := struct {
		Flags     []string `json:"flags"`
		MessageID int      `json:"mail_id"`
		MailboxID int      `json:"mailbox_id"`
	}{[]string{string(imap.FlagSeen)}, 1, 1}

	server := testutil.NewTestServer(t, http.StatusAccepted, nil, testutil.RequestExpectation{
		Method: http.MethodPatch,
		Path:   "/mail/set-flags",
		Body:   testData,
	})

	client := NewAPIClient(server.URL)

	err := client.SetMessageFlags(testData.MessageID, testData.MailboxID, testData.Flags)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestAPIGetScheduledMessages(t *testing.T) {
	scheduledAt := time.Now().Add(time.Minute).Round(0)
	testData := []Message{{
		ID:          0,
		UID:         1,
		From:        "test1",
		To:          []string{"test2"},
		Raw:         []byte("This is some test message"),
		Flags:       []string{},
		ScheduledAt: &scheduledAt,
	}}

	server := testutil.NewTestServer(t, http.StatusOK, testData, testutil.RequestExpectation{
		Method: http.MethodGet,
		Path:   "/mail/scheduled-mails/1",
	})

	client := NewAPIClient(server.URL)

	messages, err := client.GetScheduledMessages(1)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !reflect.DeepEqual(messages, testData) {
		t.Fatalf("Expected %v, got %v", testData, messages)
	}
}
