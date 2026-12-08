package account

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/yellowdogai/yellowdog-sdk-go/internal"
	"github.com/yellowdogai/yellowdog-sdk-go/optional"
)

// These tests cover the query parameters keyringClientProxy adds beyond the route. Paths and verbs are not asserted,
// because such a test would only compare a literal with its own copy.

func newKeyringTestClient(t *testing.T, handler http.HandlerFunc) *KeyringClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return NewKeyringClient(internal.NewHTTPClient(&internal.HTTPConfig{
		BaseURL:   server.URL,
		APIKey:    "test-key",
		APISecret: "test-secret",
		UserAgent: "test-agent",
		Timeout:   5 * time.Second,
	}))
}

func TestGetKeyringsSendsSlicedAndSearchFields(t *testing.T) {
	var gotQuery url.Values
	client := newKeyringTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		if _, err := io.WriteString(w, `{"items":[{"id":"ydid:keyring:1","name":"one"}],"nextSliceId":""}`); err != nil {
			t.Errorf("failed to write response: %v", err)
		}
	})

	summaries, err := client.GetKeyrings(&KeyringSearch{Name: optional.Of("one")}).ListAll(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotQuery.Get("sliced") != "true" {
		t.Errorf("expected sliced=true, got %q", gotQuery.Get("sliced"))
	}
	if gotQuery.Get("name") != "one" {
		t.Errorf("expected search field name=one, got %q", gotQuery.Get("name"))
	}
	if len(summaries) != 1 || summaries[0].Name.Or("") != "one" {
		t.Errorf("response not decoded into KeyringSummary: %+v", summaries)
	}
}
