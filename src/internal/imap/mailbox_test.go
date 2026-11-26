package imap

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/emersion/go-imap/v2"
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

func TestIMAPList(t *testing.T) {
	testData := struct {
		Owner uint
	}{1}

	server := testutil.NewTestServer(t, http.StatusOK, nil, testutil.RequestExpectation{
		Method: http.MethodGet,
		Path:   "/mailbox/list/" + strconv.Itoa(int(testData.Owner)),
	})

	client := api.NewAPIClient(server.URL)

	session := NewIMAPSession(client)
	session.User = &User{ID: testData.Owner}

	err := session.List(nil, "", []string{"*"}, nil)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestIMAPStatus(t *testing.T) {
	testData := struct {
		ID          uint32 `json:"id"`
		Owner       uint32 `json:"owner_id"`
		Name        string `json:"name"`
		UIDNext     uint32 `json:"uidnext"`
		UIDValidity uint32 `json:"uidvalidity"`
	}{}

	client := api.NewAPIClient("")

	session := NewIMAPSession(client)
	session.Mailboxes = []Mailbox{{
		ID:      testData.ID,
		Name:    testData.Name,
		UIDNext: testData.UIDNext,
	}}

	data, err := session.Status(testData.Name, &imap.StatusOptions{
		NumMessages: true,
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if data.Mailbox != testData.Name {
		t.Errorf("Expected mailbox %v, got %v", testData.Name, data.Mailbox)
	}

	if data.NumMessages == nil || *data.NumMessages != 0 {
		t.Errorf("Expected NumMessages 0, got %v", data.NumMessages)
	}
}

func TestIMAPUnauthenticatedList(t *testing.T) {
	client := api.NewAPIClient("")

	session := &IMAPSession{API: client}

	err := session.List(nil, "", []string{"*"}, nil)

	if err == nil {
		t.Fatalf("Expected authentication error, got %v", err)
	}
}

func TestIMAPSelect(t *testing.T) {
	testData := struct {
		ID   uint32
		Name string
	}{1, "Test"}

	client := api.NewAPIClient("")

	session := NewIMAPSession(client)
	session.Mailboxes = []Mailbox{{
		ID:   testData.ID,
		Name: testData.Name,
	}}

	data, err := session.Select(testData.Name, &imap.SelectOptions{})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if data.UIDValidity != testData.ID {
		t.Fatalf("Expected UIDValidity %v, got %v", testData.ID, data.UIDValidity)
	}
}

func TestIMAPUnselect(t *testing.T) {
	client := api.NewAPIClient("")

	session := NewIMAPSession(client)
	session.SelectedMailbox = &Mailbox{ID: 1}

	err := session.Unselect()

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if session.SelectedMailbox != nil {
		t.Fatalf("Expected session.SelectedMailbox to be nil, got %v", session.SelectedMailbox)
	}
}

func TestIMAPDelete(t *testing.T) {
	testData := struct {
		ID   uint32 `json:"id"`
		Name string `json:"name"`
	}{1, "Test"}

	server := testutil.NewTestServer(t, http.StatusAccepted, nil, testutil.RequestExpectation{
		Method: http.MethodDelete,
		Path:   "/mailbox/delete/" + strconv.Itoa(int(testData.ID)),
	})

	client := api.NewAPIClient(server.URL)

	session := NewIMAPSession(client)
	session.Mailboxes = []Mailbox{{
		ID:   testData.ID,
		Name: testData.Name,
	}}

	err := session.Delete(testData.Name)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
