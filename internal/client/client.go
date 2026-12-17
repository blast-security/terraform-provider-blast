// Package client is a thin HTTP client for the Blast Security External API.
package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultAPIURL   = "https://api.blast.security"
	DefaultTokenURL = "https://auth.blast.security/auth/v1/token"
	basePath        = "/api/v1/external"
	projectHeader   = "x-project-id"
)

// Config holds everything needed to talk to the API.
type Config struct {
	APIURL       string
	TokenURL     string
	ClientID     string
	ClientSecret string
	ProjectID    string // default x-project-id; empty = "All Cloud Units"
	UserAgent    string
	HTTPClient   *http.Client

	// MaxParallel caps concurrent API requests from this provider instance (0 = DefaultMaxParallel).
	MaxParallel int
	// MaxRetries is how often a request is retried after 429/502/503/504 or a network error
	// (0 = DefaultMaxRetries, negative = never).
	MaxRetries int
	// RetryWaitMin is the first backoff wait (0 = 1s). Tests set it low.
	RetryWaitMin time.Duration
}

const (
	DefaultMaxParallel = 4
	DefaultMaxRetries  = 4
)

// DefaultProjectID returns the provider-level project ID ("" means all cloud units).
func (c *Client) DefaultProjectID() string {
	if c == nil {
		return ""
	}
	return c.cfg.ProjectID
}

// Client is safe for concurrent use.
type Client struct {
	cfg  Config
	http *http.Client
	sem  chan struct{}

	mu     sync.Mutex
	token  string
	expiry time.Time
}

// APIError is returned for any non-2xx response.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("blast api: %s %s returned %d: %s", e.Method, e.Path, e.StatusCode, strings.TrimSpace(e.Body))
}

// IsNotFound reports whether err is a 404 from the API.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

func New(cfg Config) (*Client, error) {
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return nil, errors.New("client_id and client_secret are required")
	}
	if cfg.APIURL == "" {
		cfg.APIURL = DefaultAPIURL
	}
	if cfg.TokenURL == "" {
		cfg.TokenURL = DefaultTokenURL
	}
	cfg.APIURL = strings.TrimRight(cfg.APIURL, "/")
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	if cfg.MaxParallel <= 0 {
		cfg.MaxParallel = DefaultMaxParallel
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = DefaultMaxRetries
	}
	if cfg.RetryWaitMin <= 0 {
		cfg.RetryWaitMin = time.Second
	}
	return &Client{cfg: cfg, http: hc, sem: make(chan struct{}, cfg.MaxParallel)}, nil
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

// accessToken returns a cached token, refreshing it 60s before expiry.
func (c *Client) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Now().Before(c.expiry.Add(-60*time.Second)) {
		return c.token, nil
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", c.cfg.ClientSecret)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if c.cfg.UserAgent != "" {
		req.Header.Set("User-Agent", c.cfg.UserAgent)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("blast auth: requesting token: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Never echo the request (it contains the secret); the response body is safe to show.
		return "", fmt.Errorf("blast auth: token endpoint returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil || tr.AccessToken == "" {
		return "", fmt.Errorf("blast auth: unexpected token response (no access_token)")
	}

	c.token = tr.AccessToken
	switch {
	case tr.ExpiresIn > 0:
		c.expiry = time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)
	case jwtExpiry(tr.AccessToken) != (time.Time{}):
		c.expiry = jwtExpiry(tr.AccessToken)
	default:
		c.expiry = time.Now().Add(5 * time.Minute)
	}
	return c.token, nil
}

// jwtExpiry reads the exp claim without verifying the signature (the API verifies it).
func jwtExpiry(tok string) time.Time {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return time.Time{}
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if json.Unmarshal(raw, &claims) != nil || claims.Exp == 0 {
		return time.Time{}
	}
	return time.Unix(claims.Exp, 0)
}

// RequestOptions are per-call overrides.
type RequestOptions struct {
	ProjectID string // overrides the provider default when non-empty
	NoProject bool   // tenant-scoped endpoints: never send x-project-id
	Query     url.Values
}

// Do performs an authenticated JSON request against /api/v1/external{path}.
func (c *Client) Do(ctx context.Context, method, path string, opts RequestOptions, in, out any) error {
	tok, err := c.accessToken(ctx)
	if err != nil {
		return err
	}

	u := c.cfg.APIURL + basePath + path
	if len(opts.Query) > 0 {
		u += "?" + opts.Query.Encode()
	}

	var payload []byte
	if in != nil {
		if payload, err = json.Marshal(in); err != nil {
			return err
		}
	}
	project := opts.ProjectID
	if project == "" {
		project = c.cfg.ProjectID
	}

	var resp *http.Response
	for attempt := 0; ; attempt++ {
		var body io.Reader
		if payload != nil {
			body = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, u, body)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Accept", "application/json")
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if c.cfg.UserAgent != "" {
			req.Header.Set("User-Agent", c.cfg.UserAgent)
		}
		if project != "" && !opts.NoProject {
			req.Header.Set(projectHeader, project)
		}

		if err := c.acquire(ctx); err != nil {
			return err
		}
		resp, err = c.http.Do(req)
		c.release()

		retryable := err != nil && ctx.Err() == nil
		if err == nil {
			retryable = retryableStatus(method, resp.StatusCode)
		}
		if !retryable || attempt >= c.cfg.MaxRetries {
			if err != nil {
				return fmt.Errorf("blast api: %s %s: %w", method, path, err)
			}
			break
		}
		wait := backoff(c.cfg.RetryWaitMin, attempt)
		if resp != nil {
			if ra := retryAfter(resp.Header.Get("Retry-After")); ra > 0 {
				wait = ra
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Method: method, Path: path, Body: string(respBody)}
	}
	if out != nil && len(bytes.TrimSpace(respBody)) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("blast api: decoding %s %s response: %w", method, path, err)
		}
	}
	return nil
}

// Paginate fetches every page of a list endpoint. fetch returns the page items count and totalPages.
func Paginate(ctx context.Context, max int, fetch func(page int) (n int, totalPages int, err error)) error {
	for page := 0; ; page++ {
		n, total, err := fetch(page)
		if err != nil {
			return err
		}
		if n == 0 || page+1 >= total || (max > 0 && page+1 >= max) {
			return nil
		}
	}
}

// acquire takes one of the MaxParallel request slots.
func (c *Client) acquire(ctx context.Context) error {
	if c.sem == nil {
		return nil
	}
	select {
	case c.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Client) release() {
	if c.sem != nil {
		<-c.sem
	}
}

// retryableStatus: 429 and 503 mean the request was not processed, so every method retries.
// 502 and 504 may come after the server acted, so only idempotent methods retry them.
func retryableStatus(method string, code int) bool {
	switch code {
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return true
	case http.StatusBadGateway, http.StatusGatewayTimeout:
		return method != http.MethodPost && method != http.MethodPatch
	}
	return false
}

// backoff doubles from min (1s, 2s, 4s, 8s ...), capped at 30s, plus up to 25% jitter.
func backoff(min time.Duration, attempt int) time.Duration {
	d := min << attempt
	if d > 30*time.Second || d <= 0 {
		d = 30 * time.Second
	}
	return d + time.Duration(rand.Int63n(int64(d)/4+1))
}

// retryAfter parses a Retry-After header in seconds; 0 if absent or invalid. Capped at 60s.
func retryAfter(h string) time.Duration {
	n, err := strconv.Atoi(strings.TrimSpace(h))
	if err != nil || n <= 0 {
		return 0
	}
	if n > 60 {
		n = 60
	}
	return time.Duration(n) * time.Second
}
