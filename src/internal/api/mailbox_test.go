package api

import (
	"net/http"
	"reflect"
	"strconv"
	"testing"

	"kittymail.org/imap-smtp/internal/testutil"
)

func TestAPICreateMailbox(t *testing.T) {
	testData := struct {
		Owner uint   `json:"ownerId"`
		Name  string `json:"name"`
	}{1, "Test"}

	server := testutil.NewTestServer(t, http.StatusCreated, nil, testutil.RequestExpectation{
		Method: http.MethodPost,
		Path:   "/mailbox/create",
		Body:   testData,
	})

	client := NewAPIClient(server.URL)

	err := client.CreateMailbox(testData.Owner, testData.Name)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestAPIRenameMailbox(t *testing.T) {
	testData := struct {
		ID   uint   `json:"mailbox_id"`
		Name string `json:"name"`
	}{1, "Test"}

	server := testutil.NewTestServer(t, http.StatusCreated, nil, testutil.RequestExpectation{
		Method: http.MethodPatch,
		Path:   "/mailbox/set-name",
		Body:   testData,
	})

	client := NewAPIClient(server.URL)

	err := client.RenameMailbox(testData.ID, testData.Name)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

}

func TestAPIGetMailboxes(t *testing.T) {
	testData := []Mailbox{
		{ID: 1, Name: "INBOX", Delimeter: '/', UIDNext: 1},
		{ID: 2, Name: "Spam", Delimeter: '/', UIDNext: 1},
	}
	testResponse := []struct {
		ID      uint32   `json:"id"`
		Owner   uint32   `json:"owner_id"`
		Name    string   `json:"name"`
		Flags   []string `json:"flags"`
		UIDNext uint32   `json:"uidnext"`
	}{
		{testData[0].ID, testData[0].ID, testData[0].Name, []string{}, testData[0].UIDNext},
		{testData[1].ID, testData[0].ID, testData[1].Name, []string{}, testData[1].UIDNext},
	}

	server := testutil.NewTestServer(t, http.StatusOK, testData, testutil.RequestExpectation{
		Method: http.MethodGet,
		Path:   "/mailbox/list/" + strconv.Itoa(int(testResponse[0].Owner)),
	})

	client := NewAPIClient(server.URL)

	mailboxes, err := client.GetMailboxes(int(testResponse[0].Owner))

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !reflect.DeepEqual(mailboxes, testData) {
		t.Fatalf("Expected client response %v, got %v", testData, mailboxes)
	}
}

func TestAPIGetEmptyMailboxes(t *testing.T) {
	server := testutil.NewTestServer(t, http.StatusOK, []Mailbox{}, testutil.RequestExpectation{
		Method: http.MethodGet,
		Path:   "/mailbox/list/1",
	})

	client := NewAPIClient(server.URL)

	mailboxes, err := client.GetMailboxes(1)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !reflect.DeepEqual(mailboxes, []Mailbox{}) {
		t.Fatalf("Expected empty response %v, got %v", []Mailbox{}, mailboxes)
	}
}

func TestAPIDeleteMailbox(t *testing.T) {
	mailboxID := uint(1)

	server := testutil.NewTestServer(t, http.StatusAccepted, nil, testutil.RequestExpectation{
		Method: http.MethodDelete,
		Path:   "/mailbox/delete/" + strconv.Itoa(int(mailboxID)),
	})

	client := NewAPIClient(server.URL)

	err := client.DeleteMailbox(mailboxID)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
