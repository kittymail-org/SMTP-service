package smtp

import (
	"net/http"
	"testing"

	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
	"kittymail.org/imap-smtp/internal/api"
	"kittymail.org/imap-smtp/internal/testutil"
)

func TestSMTPLogin(t *testing.T) {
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

	session := &SMTPSession{
		API: client,
	}

	saslServer, err := session.Auth(sasl.Plain)
	if err != nil {
		t.Fatalf("Expected sasl server, got error: %v", err)
	}

	_, done, err := saslServer.Next(append([]byte("\x00"+testData.Name+"\x00"), testData.Password...))

	if err != nil {
		t.Fatalf("Expected no error, got error: %v", err)
	}

	if !done {
		t.Fatalf("Expected SASL authentication to be completed")
	}

	if session.User.ID != testData.ID {
		t.Fatalf("Expected user ID %d, got %d", testData.ID, session.User.ID)
	}
}

func TestSMTPWrongNameLogin(t *testing.T) {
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

	session := &SMTPSession{
		API: client,
	}

	saslServer, err := session.Auth(sasl.Plain)
	if err != nil {
		t.Fatalf("Expected sasl server, got error: %v", err)
	}

	_, done, err := saslServer.Next(
		append([]byte("\x00wrong"+testData.Name+"\x00w"), testData.Password...),
	)

	if err != smtp.ErrAuthFailed {
		t.Fatalf("Expected authentication failure, got: %v", err)
	}

	if !done {
		t.Fatal("Expected authentication to complete successfully")
	}

	if err != smtp.ErrAuthFailed {
		t.Fatalf("Expected failed login, got error: %v", err)
	}
}

func TestSMTPWrongPasswordLogin(t *testing.T) {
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

	session := &SMTPSession{
		API: client,
	}

	saslServer, err := session.Auth(sasl.Plain)
	if err != nil {
		t.Fatalf("Expected sasl server, got error: %v", err)
	}

	_, done, err := saslServer.Next(
		append([]byte("\x00"+testData.Name+"\x00wrong"), testData.Password...),
	)

	if err != smtp.ErrAuthFailed {
		t.Fatalf("Expected authentication failure, got: %v", err)
	}

	if !done {
		t.Fatal("Expected authentication not to complete successfully")
	}

	if err != smtp.ErrAuthFailed {
		t.Fatalf("Expected failed login error, got error: %v", err)
	}
}

func TestSMPTLogout(t *testing.T) {
	client := api.NewAPIClient("")

	session := &SMTPSession{
		API:  client,
		User: &User{},
	}

	err := session.Logout()

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if session.User != nil {
		t.Fatalf("Expected session.User to be nil, got %v", session.User)
	}
}
