package dxapi

import (
	"context"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	// DefaultMaxRetries is the number of times a rate-limited request is retried
	// when the provider configuration does not set max_retries.
	DefaultMaxRetries = 2

	maxRetryJitter     = 5 * time.Second
	initialBackoff     = 1 * time.Second
	maxFallbackBackoff = 60 * time.Second
)

// retryTransport retries requests that the DX Web API rejects with 429 Too Many
// Requests. The API rate limits before running the request, so retrying is safe
// for every method.
type retryTransport struct {
	base       http.RoundTripper
	maxRetries int

	now    func() time.Time
	sleep  func(ctx context.Context, d time.Duration) error
	jitter func(maxJitter time.Duration) time.Duration
}

func newRetryTransport(base http.RoundTripper, maxRetries int) *retryTransport {
	return &retryTransport{
		base:       base,
		maxRetries: maxRetries,
		now:        time.Now,
		sleep:      sleepContext,
		jitter:     randomJitter,
	}
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()

	for attempt := 0; ; attempt++ {
		attemptReq := req
		if attempt > 0 {
			var err error
			attemptReq, err = rewindRequest(req)
			if err != nil {
				return nil, err
			}
		}

		resp, err := t.base.RoundTrip(attemptReq)
		if err != nil || resp.StatusCode != http.StatusTooManyRequests || attempt >= t.maxRetries || !canRewind(req) {
			return resp, err
		}

		wait := t.retryDelay(resp, attempt)
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()

		tflog.Warn(ctx, "DX Web API rate limit reached, retrying request", map[string]any{
			"method":      req.Method,
			"path":        req.URL.Path,
			"retry":       attempt + 1,
			"max_retries": t.maxRetries,
			"wait":        wait.String(),
		})

		if err := t.sleep(ctx, wait); err != nil {
			return nil, err
		}
	}
}

// retryDelay returns how long to wait before the next attempt: the Retry-After
// header when present, otherwise exponential backoff. Both get random jitter so
// concurrent Terraform operations don't retry in lockstep.
func (t *retryTransport) retryDelay(resp *http.Response, attempt int) time.Duration {
	base, ok := t.parseRetryAfter(resp.Header.Get("Retry-After"))
	if !ok {
		base = min(initialBackoff<<attempt, maxFallbackBackoff)
	}
	return base + t.jitter(min(maxRetryJitter, base))
}

// parseRetryAfter parses a Retry-After value given either as a number of
// seconds or as an HTTP date.
func (t *retryTransport) parseRetryAfter(value string) (time.Duration, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}
	if seconds, err := strconv.Atoi(value); err == nil {
		if seconds < 0 {
			return 0, false
		}
		return time.Duration(seconds) * time.Second, true
	}
	if date, err := http.ParseTime(value); err == nil {
		return max(date.Sub(t.now()), 0), true
	}
	return 0, false
}

func canRewind(req *http.Request) bool {
	return req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
}

func rewindRequest(req *http.Request) (*http.Request, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return req, nil
	}
	body, err := req.GetBody()
	if err != nil {
		return nil, err
	}
	clone := req.Clone(req.Context())
	clone.Body = body
	return clone, nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func randomJitter(maxJitter time.Duration) time.Duration {
	if maxJitter <= 0 {
		return 0
	}
	return rand.N(maxJitter)
}
