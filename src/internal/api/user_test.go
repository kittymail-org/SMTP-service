package api

import (
	"net/http"
	"testing"

	"kittymail.org/imap-smtp/internal/testutil"
)

func TestAPISuccessfulLogin(t *testing.T) {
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

	client := NewAPIClient(server.URL)

	userID, err := client.Login(testData.Name, testData.Password)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if userID != testData.ID {
		t.Fatalf("Expected user ID 1, got %d", userID)
	}
}

func TestAPIWrongNameLogin(t *testing.T) {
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

	client := NewAPIClient(server.URL)

	userID, err := client.Login("wrong"+testData.Name, testData.Password)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if userID != -1 {
		t.Fatalf("Expected user ID -1, got %d", userID)
	}
}

func TestAPIWrongPasswordLogin(t *testing.T) {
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

	client := NewAPIClient(server.URL)

	userID, err := client.Login(testData.Name, append([]byte("wrong"), testData.Password...))

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if userID != -1 {
		t.Fatalf("Expected user ID -1, got %d", userID)
	}
}
