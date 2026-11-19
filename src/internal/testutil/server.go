package testutil

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

type RequestExpectation struct {
	Method string
	Path   string
	Query  map[string][]string
	Body   any
}

func NewTestServer(
	t *testing.T,
	status int,
	response any,
	expected RequestExpectation,
) *httptest.Server {
	t.Helper()

	requestReceived := false

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestReceived = true

		if r.Method != expected.Method {
			t.Errorf("Unexpected method: got %s, want %s", r.Method, expected.Method)
		}

		if r.URL.Path != expected.Path {
			t.Errorf("Unexpected path: got %s, want %s", r.URL.Path, expected.Path)
		}

		if expected.Query != nil && !reflect.DeepEqual(
			map[string][]string(r.URL.Query()),
			expected.Query,
		) {
			t.Errorf("Unexpected query parameters: got %v, want %v",
				r.URL.Query(), expected.Query)
		}

		if expected.Body != nil {
			actualBody, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("Failed to read request body: %v", err)
			} else {
				expectedBody, err := json.Marshal(expected.Body)
				if err != nil {
					t.Errorf("Failed to marshal expected body: %v", err)
				} else if !jsonEqual(actualBody, expectedBody) {
					t.Errorf("Unexpected request body: got %s, want %s",
						actualBody, expectedBody)
				}
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(response)
	}))

	t.Cleanup(func() {
		server.Close()
		if !requestReceived {
			t.Error("Expected request was never received")
		}
	})

	return server
}

func jsonEqual(a, b []byte) bool {
	var actual, expected any

	if json.Unmarshal(a, &actual) != nil {
		return false
	}

	if json.Unmarshal(b, &expected) != nil {
		return false
	}

	return reflect.DeepEqual(actual, expected)
}
