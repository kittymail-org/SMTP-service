package api

import (
	"net/http"
	"testing"

	"kittymail.org/imap-smtp/internal/testutil"
)

func TestAPISuccessfulLogin(t *testing.T) {
	type TestData struct {
		ID       int    `json:"id"`
		Email    string `json:"email"`
		Password []byte `json:"password"`
	}
	testData := TestData{
		ID:       1,
		Email:    "testusername",
		Password: []byte("testpassword"),
	}

	server := testutil.NewTestServer(http.StatusOK, testData)
	defer server.Close()

	client := NewClient(server.URL)

	userID := client.Login(testData.Email, testData.Password)

	if userID != testData.ID {
		t.Errorf("Expected user ID 1, got %d", userID)
	}
}

func TestAPIWrongEmailLogin(t *testing.T) {
	type TestData struct {
		ID       int    `json:"id"`
		Email    string `json:"email"`
		Password []byte `json:"password"`
	}
	testData := TestData{
		ID:       1,
		Email:    "testusername",
		Password: []byte("testpassword"),
	}

	server := testutil.NewTestServer(http.StatusOK, testData)
	defer server.Close()

	client := NewClient(server.URL)

	userID := client.Login("wrong"+testData.Email, testData.Password)

	if userID != -1 {
		t.Errorf("Expected user ID -1, got %d", userID)
	}
}

func TestAPIWrongPasswordLogin(t *testing.T) {
	type TestData struct {
		ID       int    `json:"id"`
		Email    string `json:"email"`
		Password []byte `json:"password"`
	}
	testData := TestData{
		ID:       1,
		Email:    "testusername",
		Password: []byte("testpassword"),
	}

	server := testutil.NewTestServer(http.StatusOK, testData)
	defer server.Close()

	client := NewClient(server.URL)

	userID := client.Login(testData.Email, append([]byte("wrong"), testData.Password...))

	if userID != -1 {
		t.Errorf("Expected user ID -1, got %d", userID)
	}
}
