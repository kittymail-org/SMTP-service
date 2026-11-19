package imap

import (
	"net/http"
	"testing"

	"github.com/emersion/go-imap/v2/imapserver"
	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/testutil"
)

func TestIMAPLogin(t *testing.T) {
	testData := struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Password []byte `json:"password"`
	}{1, "testusername", []byte("testpassword")}

	server := testutil.NewTestServer(t, http.StatusOK, testData, testutil.RequestExpectation{
		Method: http.MethodGet,
		Path:   "/user/get",
		Query:  map[string][]string{"Name": {testData.Name}},
	})

	client := api.NewAPIClient(server.URL)

	session := &IMAPSession{
		API: client,
	}

	err := session.Login(testData.Name, string(testData.Password))

	if err != nil {
		t.Fatalf("Expected no error, got error: %v", err)
	}

	if session.User.ID != uint(testData.ID) {
		t.Fatalf("Expected user ID %d, got %d", testData.ID, session.User.ID)
	}
}

func TestIMAPWrongNameLogin(t *testing.T) {
	testData := struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Password []byte `json:"password"`
	}{1, "testusername", []byte("testpassword")}

	server := testutil.NewTestServer(t, http.StatusOK, testData, testutil.RequestExpectation{
		Method: http.MethodGet,
		Path:   "/user/get",
		Query:  map[string][]string{"Name": {"wrong" + testData.Name}},
	})

	client := api.NewAPIClient(server.URL)

	session := &IMAPSession{
		API: client,
	}

	err := session.Login("wrong"+testData.Name, string(testData.Password))

	if err != imapserver.ErrAuthFailed {
		t.Fatalf("Expected failed login error, got error: %v", err)
	}
}

func TestIMAPWrongPasswordLogin(t *testing.T) {
	testData := struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Password []byte `json:"password"`
	}{1, "testusername", []byte("testpassword")}

	server := testutil.NewTestServer(t, http.StatusOK, testData, testutil.RequestExpectation{
		Method: http.MethodGet,
		Path:   "/user/get",
		Query:  map[string][]string{"Name": {testData.Name}},
	})

	client := api.NewAPIClient(server.URL)

	session := &IMAPSession{
		API: client,
	}

	err := session.Login(testData.Name, "wrong"+string(testData.Password))

	if err != imapserver.ErrAuthFailed {
		t.Fatalf("Expected failed login error, got error: %v", err)
	}
}
