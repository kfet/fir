package mcp

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// retryPolicy bounds the 429/503 back-off.
type retryPolicy struct {
	maxAttempts int           // total attempts, including the first
	maxWait     time.Duration // cap on a single wait; a longer Retry-After gives up
	defaultWait time.Duration // wait for a 429 without a usable Retry-After
}

var defaultRetryPolicy = retryPolicy{maxAttempts: 3, maxWait: 30 * time.Second, defaultWait: time.Second}

// retryLayer retries rate-limited requests (HTTP 429, and 503 carrying
// Retry-After), honouring Retry-After. Without it the SDK's server/discover
// probe treats a 429 like any other error and falls back to initialize.
func retryLayer(p retryPolicy) layer {
	return func(next http.RoundTripper) http.RoundTripper {
		return &retryRoundTripper{base: next, policy: p}
	}
}

type retryRoundTripper struct {
	base   http.RoundTripper
	policy retryPolicy
}

func (t *retryRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	for attempt := 1; ; attempt++ {
		r := req
		if attempt > 1 {
			r = req.Clone(ctx)
			if req.Body != nil && req.Body != http.NoBody {
				body, err := req.GetBody()
				if err != nil {
					return nil, err
				}
				r.Body = body
			}
		}
		resp, err := t.base.RoundTrip(r)
		if err != nil || attempt >= t.policy.maxAttempts {
			return resp, err
		}
		wait, ok := t.retryAfter(resp)
		if !ok || wait > t.policy.maxWait {
			return resp, nil
		}
		// A body we cannot rewind cannot be replayed: hand back the response.
		if req.Body != nil && req.Body != http.NoBody && req.GetBody == nil {
			return resp, nil
		}
		drainAndClose(resp)
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

// retryAfter reports whether resp should be retried and after how long.
func (t *retryRoundTripper) retryAfter(resp *http.Response) (time.Duration, bool) {
	h := resp.Header.Get("Retry-After")
	switch resp.StatusCode {
	case http.StatusTooManyRequests:
		if d, ok := parseRetryAfter(h, time.Now()); ok {
			return d, true
		}
		return t.policy.defaultWait, true
	case http.StatusServiceUnavailable:
		return parseRetryAfter(h, time.Now())
	}
	return 0, false
}

// parseRetryAfter parses a Retry-After value: delay-seconds or an HTTP-date.
func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	if n, err := strconv.Atoi(v); err == nil {
		if n < 0 {
			return 0, false
		}
		// Clamp so a huge value cannot overflow into a negative wait.
		return time.Duration(min(n, 1<<20)) * time.Second, true
	}
	when, err := http.ParseTime(v)
	if err != nil {
		return 0, false
	}
	d := when.Sub(now)
	if d < 0 {
		d = 0
	}
	return d, true
}
