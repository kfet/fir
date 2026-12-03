package mcp

import (
	"net/http"
	"net/url"
)

// layer wraps a RoundTripper with one piece of MCP HTTP behaviour. A layer
// returns next unchanged when it has nothing to do for this server.
type layer func(next http.RoundTripper) http.RoundTripper

// mcpHTTPClient builds the *http.Client for an HTTP MCP transport (SSE and
// Streamable) from the ordered middleware chain below.
//
// Order, outermost first (a request passes through them top to bottom):
//
//  1. retry   — 429 / 503+Retry-After back-off. Outside OAuth on purpose:
//     every attempt re-enters the auth layer, so it picks up a token that
//     was refreshed while we waited, and a 401 on a retried attempt still
//     gets the auth layer's normal one-shot recovery. Were retry inside
//     OAuth, it would replay a possibly stale bearer and the auth layer
//     would only ever see the final response.
//  2. headers — configured static headers, same-origin only.
//  3. oauth   — bearer attachment and 401 recovery.
//
// Adding a layer is a one-line change to the slice.
func mcpHTTPClient(sa *serverAuth, cfg ServerConfig) *http.Client {
	layers := []layer{
		retryLayer(defaultRetryPolicy),
		headersLayer(cfg),
		oauthLayer(sa),
	}
	var rt http.RoundTripper = http.DefaultTransport
	for i := len(layers) - 1; i >= 0; i-- {
		rt = layers[i](rt)
	}
	c := &http.Client{
		// No Timeout: streamable/SSE transports hold long-lived responses, and
		// http.Client.Timeout covers the whole body read, not just the headers.
		Transport: rt,
	}
	// The MCP data path has no legitimate redirect. Once a credential or a
	// configured header can ride on a request, following one would re-issue it
	// against a location the server chose; returning the 30x makes the SDK
	// fail loudly. Without either, keep net/http's default policy.
	if sa != nil || len(cfg.Headers) > 0 {
		c.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}
	return c
}

// oauthLayer attaches the server's bearer token and handles 401s. No-op when
// the server needs no auth handling.
func oauthLayer(sa *serverAuth) layer {
	return func(next http.RoundTripper) http.RoundTripper {
		if sa == nil {
			return next
		}
		return &oauthRoundTripper{base: next, sa: sa}
	}
}

// headersLayer adds cfg.Headers to requests sent to the configured
// endpoint's origin. No-op when there are no headers or the URL is invalid.
func headersLayer(cfg ServerConfig) layer {
	return func(next http.RoundTripper) http.RoundTripper {
		if len(cfg.Headers) == 0 {
			return next
		}
		u, err := url.Parse(cfg.URL)
		if err != nil {
			return next
		}
		return &headerRoundTripper{base: next, origin: originOf(u), headers: cfg.Headers}
	}
}
