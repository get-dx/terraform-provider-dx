package dxapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

const tooManyRequestsBody = `{"ok":false,"error":"too_many_requests"}`

// newRetryTestClient returns a client whose retries record their waits instead
// of sleeping, and whose jitter is zero.
func newRetryTestClient(t *testing.T, baseURL string, maxRetries int) (*Client, *[]time.Duration) {
	t.Helper()

	client := NewClient(baseURL, "token", "test", maxRetries)
	transport, ok := client.httpClient.Transport.(*retryTransport)
	if !ok {
		t.Fatalf("expected *retryTransport, got %T", client.httpClient.Transport)
	}

	var waits []time.Duration
	transport.sleep = func(ctx context.Context, d time.Duration) error {
		waits = append(waits, d)
		return ctx.Err()
	}
	transport.jitter = func(time.Duration) time.Duration { return 0 }

	return client, &waits
}

func writeTooManyRequests(w http.ResponseWriter, retryAfter string) {
	if retryAfter != "" {
		w.Header().Set("Retry-After", retryAfter)
	}
	w.WriteHeader(http.StatusTooManyRequests)
	_, _ = w.Write([]byte(tooManyRequestsBody))
}

func TestRetryAfterRateLimit(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			writeTooManyRequests(w, "60")
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"entity_relations":[{"identifier":"tgt","name":"Target"}],"response_metadata":{"next_cursor":null}}`))
	}))
	defer server.Close()

	client, waits := newRetryTestClient(t, server.URL, DefaultMaxRetries)

	exists, err := client.RelationEdgeExists(context.Background(), "rel", "src", "tgt")
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if !exists {
		t.Fatal("expected edge to exist")
	}
	if got := requests.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}
	if len(*waits) != 1 || (*waits)[0] != 60*time.Second {
		t.Fatalf("expected one 60s wait, got %v", *waits)
	}
}

func TestRetryResendsRequestBody(t *testing.T) {
	var bodies []map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decoding body: %s", err)
		}
		bodies = append(bodies, body)

		if len(bodies) == 1 {
			writeTooManyRequests(w, "1")
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client, _ := newRetryTestClient(t, server.URL, DefaultMaxRetries)

	if err := client.AddRelationEdge(context.Background(), "rel", "src", "tgt"); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if len(bodies) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(bodies))
	}
	for i, body := range bodies {
		if body["relation_identifier"] != "rel" || body["source_entity_identifier"] != "src" || body["target_entity_identifier"] != "tgt" {
			t.Errorf("request %d body = %v", i+1, body)
		}
	}
}

func TestRetryGivesUpAfterMaxRetries(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		writeTooManyRequests(w, "60")
	}))
	defer server.Close()

	client, waits := newRetryTestClient(t, server.URL, DefaultMaxRetries)

	_, err := client.RelationEdgeExists(context.Background(), "rel", "src", "tgt")

	var apiErr *RelationEdgeAPIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusTooManyRequests || apiErr.Code != "too_many_requests" {
		t.Fatalf("expected too_many_requests API error, got %v", err)
	}
	if got := requests.Load(); got != 3 {
		t.Fatalf("expected 3 requests, got %d", got)
	}
	if len(*waits) != 2 {
		t.Fatalf("expected 2 waits, got %v", *waits)
	}
}

func TestRetryDisabled(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		writeTooManyRequests(w, "60")
	}))
	defer server.Close()

	client, waits := newRetryTestClient(t, server.URL, 0)

	_, err := client.RelationEdgeExists(context.Background(), "rel", "src", "tgt")

	var apiErr *RelationEdgeAPIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 API error, got %v", err)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
	if len(*waits) != 0 {
		t.Fatalf("expected no waits, got %v", *waits)
	}
}

func TestRetryBacksOffWithoutRetryAfter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeTooManyRequests(w, "")
	}))
	defer server.Close()

	client, waits := newRetryTestClient(t, server.URL, 3)

	if _, err := client.RelationEdgeExists(context.Background(), "rel", "src", "tgt"); err == nil {
		t.Fatal("expected error")
	}

	want := []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second}
	if len(*waits) != len(want) {
		t.Fatalf("waits = %v, want %v", *waits, want)
	}
	for i := range want {
		if (*waits)[i] != want[i] {
			t.Fatalf("waits = %v, want %v", *waits, want)
		}
	}
}

func TestRetryStopsWhenContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		cancel()
		writeTooManyRequests(w, "60")
	}))
	defer server.Close()

	client := NewClient(server.URL, "token", "test", DefaultMaxRetries)

	start := time.Now()
	_, err := client.RelationEdgeExists(ctx, "rel", "src", "tgt")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("expected canceled wait to return promptly, took %s", elapsed)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}

func TestRetryDelay(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		retryAfter string
		attempt    int
		want       time.Duration
	}{
		{name: "seconds", retryAfter: "60", want: 60*time.Second + 5*time.Second},
		{name: "zero seconds", retryAfter: "0", want: 0},
		{name: "http date", retryAfter: now.Add(30 * time.Second).Format(http.TimeFormat), want: 30*time.Second + 5*time.Second},
		{name: "http date in the past", retryAfter: now.Add(-30 * time.Second).Format(http.TimeFormat), want: 0},
		{name: "missing header", attempt: 0, want: 1*time.Second + 1*time.Second},
		{name: "missing header later attempt", attempt: 2, want: 4*time.Second + 4*time.Second},
		{name: "fallback is capped", attempt: 10, want: 60*time.Second + 5*time.Second},
		{name: "invalid header", retryAfter: "soon", attempt: 1, want: 2*time.Second + 2*time.Second},
		{name: "negative seconds", retryAfter: "-5", attempt: 0, want: 1*time.Second + 1*time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := newRetryTransport(http.DefaultTransport, DefaultMaxRetries)
			transport.now = func() time.Time { return now }
			transport.jitter = func(maxJitter time.Duration) time.Duration { return maxJitter }

			resp := &http.Response{Header: http.Header{}}
			if tt.retryAfter != "" {
				resp.Header.Set("Retry-After", tt.retryAfter)
			}

			if got := transport.retryDelay(resp, tt.attempt); got != tt.want {
				t.Fatalf("retryDelay() = %s, want %s", got, tt.want)
			}
		})
	}
}
