package api

import (
	"net/http"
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
