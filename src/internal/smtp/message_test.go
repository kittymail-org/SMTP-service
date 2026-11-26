package smtp

import (
	"bytes"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/testutil"
)

func TestSMTPMail(t *testing.T) {
	username := "testusername@example.com"
	usernameCut, _, _ := strings.Cut(username, "@")

	client := api.NewAPIClient("")

	session := SMTPSession{API: client, User: &User{ID: 1, Name: usernameCut}}

	err := session.Mail(username, nil)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if session.From != username {
		t.Fatalf("Expected session.From to be %v, got %v", username, session.From)
	}
}

func TestSMTPRcpt(t *testing.T) {
	username := "testusername@example.com"
	usernameCut, _, _ := strings.Cut(username, "@")

	params := url.Values{}
	params.Add("Name", usernameCut)

	server := testutil.NewTestServer(t, http.StatusOK, struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Password []byte `json:"password"`
	}{1, usernameCut, []byte("0")}, testutil.RequestExpectation{
		Method: http.MethodGet,
		Path:   "/user/get",
		Query:  params,
	})

	client := api.NewAPIClient(server.URL)

	session := SMTPSession{API: client}

	err := session.Rcpt(username, nil)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !reflect.DeepEqual(session.To, []string{username}) {
		t.Fatalf("Expected session.To to be %v, got %v", []string{username}, session.To)
	}
}

func TestSMTPReset(t *testing.T) {
	client := api.NewAPIClient("")

	session := SMTPSession{API: client, From: "test1", To: []string{"test2"}}

	session.Reset()

	if session.From != "" {
		t.Fatalf("Expected session.From to be empty, got %v", session.From)
	}

	if !reflect.DeepEqual(session.To, []string{}) {
		t.Fatalf("Expected session.To to be empty, got %v", session.To)
	}
}

func TestSMTPData(t *testing.T) {
	testData := struct {
		From  string   `json:"from"`
		To    []string `json:"to"`
		Raw   []byte   `json:"raw"`
		Flags []string `json:"flags"`
	}{"test1", []string{"test2"}, []byte("From: test1@example.com\r\nTo: test2@example.com\r\nSubject: Test Message\r\n\r\nThis is some test message"), []string{}}

	server := testutil.NewTestServer(t, http.StatusOK, nil, testutil.RequestExpectation{
		Method: http.MethodPost,
		Path:   "/mail/create-by-adress",
		Body:   testData,
	})

	client := api.NewAPIClient(server.URL)

	session := SMTPSession{API: client, User: &User{ID: 1, Name: testData.From}, From: testData.From, To: testData.To}

	err := session.Data(bytes.NewReader(testData.Raw))

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

}
