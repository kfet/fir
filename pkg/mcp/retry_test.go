package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var fastRetry = retryPolicy{maxAttempts: 3, maxWait: 30 * time.Second, defaultWait: 0}

func retryClient(p retryPolicy) *http.Client {
	return &http.Client{Transport: retryLayer(p)(http.DefaultTransport)}
}

// statusSequence serves the given statuses in order (then 200), recording bodies.
func statusSequence(t *testing.T, retryAfter string, statuses ...int) (*httptest.Server, *[]string) {
	var mu sync.Mutex
	var bodies []string
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		i := n
		n++
		mu.Unlock()
		if i < len(statuses) {
			if retryAfter != "" {
				w.Header().Set("Retry-After", retryAfter)
			}
			w.WriteHeader(statuses[i])
			return
		}
		_, _ = io.WriteString(w, "ok")
	}))
	t.Cleanup(srv.Close)
	return srv, &bodies
}

func TestRetry429Then200ReplaysBody(t *testing.T) {
	srv, bodies := statusSequence(t, "0", http.StatusTooManyRequests)
	resp, err := retryClient(fastRetry).Post(srv.URL, "text/plain", bytes.NewReader([]byte("payload")))
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, []string{"payload", "payload"}, *bodies)
}

func TestRetry503OnlyWithRetryAfter(t *testing.T) {
	srv, bodies := statusSequence(t, "", http.StatusServiceUnavailable)
	resp, err := retryClient(fastRetry).Get(srv.URL)
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
	assert.Len(t, *bodies, 1)

	srv, bodies = statusSequence(t, "0", http.StatusServiceUnavailable)
	resp, err = retryClient(fastRetry).Get(srv.URL)
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Len(t, *bodies, 2)
}

func TestRetryAfterHTTPDate(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	d, ok := parseRetryAfter(now.Add(7*time.Second).Format(http.TimeFormat), now)
	require.True(t, ok)
	assert.Equal(t, 7*time.Second, d)
	d, ok = parseRetryAfter(now.Add(-time.Minute).Format(http.TimeFormat), now)
	require.True(t, ok)
	assert.Zero(t, d, "a past date means retry now")
	_, ok = parseRetryAfter("soon", now)
	assert.False(t, ok)
	d, ok = parseRetryAfter("99999999999999999", now)
	require.True(t, ok)
	assert.Greater(t, d, time.Hour, "huge values clamp instead of overflowing")
	_, ok = parseRetryAfter("-1", now)
	assert.False(t, ok)

	// End to end: a date in the past retries immediately.
	srv, bodies := statusSequence(t, time.Now().Add(-time.Hour).UTC().Format(http.TimeFormat), http.StatusTooManyRequests)
	resp, err := retryClient(fastRetry).Get(srv.URL)
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Len(t, *bodies, 2)
}

func TestRetryCapsExceeded(t *testing.T) {
	// Attempt cap: three 429s exhaust 3 attempts; the last 429 is returned.
	srv, bodies := statusSequence(t, "0", 429, 429, 429)
	resp, err := retryClient(fastRetry).Get(srv.URL)
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	assert.Len(t, *bodies, 3)

	// Wait cap: Retry-After beyond maxWait is returned without waiting.
	srv, bodies = statusSequence(t, "3600", 429)
	resp, err = retryClient(fastRetry).Get(srv.URL)
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	assert.Len(t, *bodies, 1)
}

func TestRetryContextCancel(t *testing.T) {
	hit := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "20")
		w.WriteHeader(http.StatusTooManyRequests)
		hit <- struct{}{}
	}))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithCancel(context.Background())
	go func() { <-hit; cancel() }()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	_, err := retryClient(fastRetry).Do(req)
	require.ErrorIs(t, err, context.Canceled)
}

func TestRetryUnreplayableBodyReturnsResponse(t *testing.T) {
	srv, bodies := statusSequence(t, "0", http.StatusTooManyRequests)
	req, _ := http.NewRequest(http.MethodPost, srv.URL, io.NopCloser(bytes.NewReader([]byte("x"))))
	require.Nil(t, req.GetBody)
	resp, err := retryClient(fastRetry).Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	assert.Len(t, *bodies, 1)
}

// TestDiscoverSurvives429 checks the reason the retry layer exists: one 429 on
// server/discover must not push the SDK into the legacy initialize fallback.
func TestDiscoverSurvives429(t *testing.T) {
	server := sdk.NewServer(&sdk.Implementation{Name: "rl", Version: "1"}, nil)
	inner := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return server }, &sdk.StreamableHTTPOptions{Stateless: true})
	var limited atomic.Bool
	var mu sync.Mutex
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			b, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(b))
			var msg struct{ Method string }
			_ = json.Unmarshal(b, &msg)
			mu.Lock()
			methods = append(methods, msg.Method)
			mu.Unlock()
			if msg.Method == "server/discover" && limited.CompareAndSwap(false, true) {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
		}
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)

	cfg := ServerConfig{Transport: "streamable", URL: srv.URL}
	tr := &sdk.StreamableClientTransport{Endpoint: srv.URL, HTTPClient: mcpHTTPClient(nil, cfg)}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "c", Version: "1"}, nil).Connect(ctx, tr, nil)
	require.NoError(t, err)
	defer cs.Close()

	mu.Lock()
	defer mu.Unlock()
	assert.True(t, limited.Load())
	assert.GreaterOrEqual(t, countOf(methods, "server/discover"), 2)
	assert.Zero(t, countOf(methods, "initialize"), "must not fall back to initialize: %v", methods)
}

func countOf(xs []string, v string) int {
	n := 0
	for _, x := range xs {
		if x == v {
			n++
		}
	}
	return n
}
