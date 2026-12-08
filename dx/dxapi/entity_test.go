package dxapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetEntityNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"ok":false,"error":"not_found"}`))
	}))
	defer server.Close()

	_, err := NewClient(server.URL, "token", "test", DefaultMaxRetries).GetEntity(context.Background(), "gone")
	var notFound *EntityNotFoundError
	if !errors.As(err, &notFound) || notFound.Identifier != "gone" {
		t.Fatalf("want EntityNotFoundError for gone, got %v", err)
	}
}
