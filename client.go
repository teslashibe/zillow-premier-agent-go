package zillowpremieragent

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (c *Client) getBytes(ctx context.Context, path string, query url.Values) ([]byte, int, error) {
	full := baseURL + normalizePath(path)
	if len(query) > 0 {
		full += "?" + query.Encode()
	}
	return c.doRetried(ctx, http.MethodGet, full, nil, "")
}

// normalizePath reduces a full URL (which the agent sometimes passes by
// mistake, e.g. "https://www.zillow.com/account/") to a clean leading-slash
// path, so baseURL+path never doubles the scheme/host.
func normalizePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return "/"
	}
	if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") || strings.HasPrefix(p, "//") {
		if u, err := url.Parse(p); err == nil {
			p = u.EscapedPath()
			if u.RawQuery != "" {
				p += "?" + u.RawQuery
			}
		}
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return p
}

// getJSON fetches a path expected to return JSON, sending Accept: */*
// and the same `Sec-Fetch-*` triple browsers use for XHRs — the
// www.zillow.com proxy rejects requests that look too "document-like".
func (c *Client) getJSON(ctx context.Context, path string) ([]byte, int, error) {
	full := baseURL + normalizePath(path)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, full, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	c.setJSONHeaders(req)
	return c.doRetriedReq(ctx, req)
}

func (c *Client) doRetried(ctx context.Context, method, rawURL string, body []byte, contentType string) ([]byte, int, error) {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			wait := c.backoff(attempt)
			select {
			case <-ctx.Done():
				return nil, 0, ctx.Err()
			case <-time.After(wait):
			}
		}
		raw, status, err := c.doRequest(ctx, method, rawURL, body, contentType)
		if err == nil {
			return raw, status, nil
		}
		lastErr = err
		if errors.Is(err, ErrRateLimited) {
			continue
		}
		var httpErr *HTTPError
		if errors.As(err, &httpErr) && httpErr.StatusCode >= 500 {
			continue
		}
		return nil, status, err
	}
	return nil, 0, lastErr
}

// doRetriedReq is a variant of doRetried for callers that have
// already built a fully-formed *http.Request (typically because they
// need custom headers — getJSON does this for the Sec-Fetch-Site:
// same-origin + Accept: */* combo the XHR endpoints want).
func (c *Client) doRetriedReq(ctx context.Context, baseReq *http.Request) ([]byte, int, error) {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			wait := c.backoff(attempt)
			select {
			case <-ctx.Done():
				return nil, 0, ctx.Err()
			case <-time.After(wait):
			}
		}
		req := baseReq.Clone(ctx)
		raw, status, err := c.executeRequest(ctx, req)
		if err == nil {
			return raw, status, nil
		}
		lastErr = err
		if errors.Is(err, ErrRateLimited) {
			continue
		}
		var httpErr *HTTPError
		if errors.As(err, &httpErr) && httpErr.StatusCode >= 500 {
			continue
		}
		return nil, status, err
	}
	return nil, 0, lastErr
}

func (c *Client) doRequest(ctx context.Context, method, rawURL string, body []byte, contentType string) ([]byte, int, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	c.setCommonHeaders(req, contentType)
	return c.executeRequest(ctx, req)
}

// executeRequest is the shared body of doRequest + doRetriedReq. It
// handles rate-limit gap, request execution, body slurp, and the
// status-code switch that surfaces ErrBotChallenge on PerimeterX 403s.
func (c *Client) executeRequest(ctx context.Context, req *http.Request) ([]byte, int, error) {
	c.waitForGap(ctx)
	if ctx.Err() != nil {
		return nil, 0, ctx.Err()
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()

	raw, err := readDecompressed(resp)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("%w: reading body: %v", ErrRequestFailed, err)
	}

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusNoContent:
		return raw, resp.StatusCode, nil
	case http.StatusUnauthorized:
		return nil, resp.StatusCode, ErrUnauthorized
	case http.StatusForbidden:
		if resp.Header.Get("x-px-blocked") == "1" ||
			bytes.Contains(raw, []byte("PerimeterX")) ||
			bytes.Contains(raw, []byte("Access to this page has been denied")) {
			return nil, resp.StatusCode, fmt.Errorf("%w (HTTP 403)", ErrBotChallenge)
		}
		return nil, resp.StatusCode, ErrForbidden
	case http.StatusNotFound:
		return nil, resp.StatusCode, ErrNotFound
	case http.StatusTooManyRequests:
		c.gapMu.Lock()
		if earliest := time.Now().Add(60 * time.Second); c.lastReqAt.Before(earliest) {
			c.lastReqAt = earliest
		}
		c.gapMu.Unlock()
		return nil, resp.StatusCode, fmt.Errorf("%w: 429", ErrRateLimited)
	default:
		return nil, resp.StatusCode, &HTTPError{StatusCode: resp.StatusCode, Body: truncate(string(raw), 256)}
	}
}

func (c *Client) setCommonHeaders(req *http.Request, contentType string) {
	ua := c.userAgent
	c.authMu.RLock()
	if c.auth.UserAgent != "" {
		ua = c.auth.UserAgent
	}
	cookieHeader := c.auth.CookieHeader
	c.authMu.RUnlock()

	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Referer", baseURL+"/")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if cookieHeader != "" {
		req.Header.Set("Cookie", cookieHeader)
	}
}

// setJSONHeaders is the XHR-shaped header set used by browser-side
// JS calling the rental-manager proxy. The combination of
// `Accept: */*`, `Sec-Fetch-Site: same-origin`, `Sec-Fetch-Mode: cors`,
// `Sec-Fetch-Dest: empty`, and a `Referer: …/premier-agent/` is what
// distinguishes a legitimate XHR from a page load — the proxy 403s or
// 404s requests that look document-shaped.
func (c *Client) setJSONHeaders(req *http.Request) {
	ua := c.userAgent
	c.authMu.RLock()
	if c.auth.UserAgent != "" {
		ua = c.auth.UserAgent
	}
	cookieHeader := c.auth.CookieHeader
	c.authMu.RUnlock()

	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Referer", baseURL+"/premier-agent/")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if cookieHeader != "" {
		req.Header.Set("Cookie", cookieHeader)
	}
}

func (c *Client) backoff(attempt int) time.Duration {
	return time.Duration(math.Pow(2, float64(attempt-1))) * c.retryBase
}

func (c *Client) waitForGap(ctx context.Context) {
	c.gapMu.Lock()
	now := time.Now()
	next := c.lastReqAt.Add(c.minGap)
	if now.After(next) {
		next = now
	}
	c.lastReqAt = next
	c.gapMu.Unlock()
	if wait := time.Until(next); wait > 0 {
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
}

// readDecompressed reads resp.Body while transparently handling
// Content-Encoding: gzip. Brotli ("br") is not handled here — if
// Zillow's proxy ever responds br, callers will see a parse error
// (no stdlib brotli decoder; we'd add github.com/andybalholm/brotli
// at that point). Today the proxy negotiates gzip when we send
// `Accept-Encoding: gzip, deflate, br`.
func readDecompressed(resp *http.Response) ([]byte, error) {
	body := resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		zr, err := gzip.NewReader(body)
		if err != nil {
			return nil, fmt.Errorf("gzip reader: %w", err)
		}
		defer zr.Close()
		return io.ReadAll(zr)
	}
	return io.ReadAll(body)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
