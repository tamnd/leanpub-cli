// Package leanpub is the library behind the leanpub command: the HTTP client,
// request shaping, and the typed data models for Leanpub.
//
// Two open JSON endpoints are used: the book detail endpoint at
// leanpub.com/{slug}.json and the bookstore browse/search endpoint at
// leanpub.com/bookstore.json. Both require no authentication.
package leanpub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to Leanpub.
const DefaultUserAgent = "leanpub/dev (+https://github.com/tamnd/leanpub-cli)"

// ErrNotFound is returned when the API returns 404 for a book slug.
var ErrNotFound = errors.New("not found")

// Config holds constructor parameters for Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://leanpub.com",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   15 * time.Second,
	}
}

// Client talks to Leanpub over HTTP.
type Client struct {
	httpClient *http.Client
	cfg        Config
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client configured by cfg.
func NewClient(cfg Config) *Client {
	if cfg.UserAgent == "" {
		cfg.UserAgent = DefaultUserAgent
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://leanpub.com"
	}
	return &Client{
		httpClient: &http.Client{Timeout: cfg.Timeout},
		cfg:        cfg,
	}
}

// GetBook fetches and returns a single book by slug.
// Returns ErrNotFound when the API returns 404.
func (c *Client) GetBook(ctx context.Context, slug string) (Book, error) {
	rawURL := c.cfg.BaseURL + "/" + slug + ".json"
	var w bookWire
	if err := c.getJSON(ctx, rawURL, &w); err != nil {
		return Book{}, err
	}
	return wireToBook(w), nil
}

// Search performs a full-text search in the Leanpub bookstore.
// category may be empty. limit is the max number of books to return (0 means no limit).
func (c *Client) Search(ctx context.Context, query, category string, limit int) ([]Book, error) {
	return c.browse(ctx, query, category, limit)
}

// Top returns the front-page bookstore listing (no search text).
// category may be empty. limit is the max number of books to return (0 means no limit).
func (c *Client) Top(ctx context.Context, category string, limit int) ([]Book, error) {
	return c.browse(ctx, "", category, limit)
}

// Categories returns the static list of known Leanpub categories.
func (c *Client) Categories() []Category {
	return staticCategories
}

// browse fetches bookstore pages until limit books are collected or pages run out.
func (c *Client) browse(ctx context.Context, query, category string, limit int) ([]Book, error) {
	var books []Book
	page := 1
	for {
		params := url.Values{}
		params.Set("page", fmt.Sprintf("%d", page))
		if query != "" {
			params.Set("search_text", query)
		}
		if category != "" {
			params.Set("category_id", category)
		}
		rawURL := c.cfg.BaseURL + "/bookstore.json?" + params.Encode()

		var resp bookstoreResponse
		if err := c.getJSON(ctx, rawURL, &resp); err != nil {
			return books, err
		}

		for _, w := range resp.Books {
			books = append(books, wireToBook(w))
			if limit > 0 && len(books) >= limit {
				return books, nil
			}
		}

		if page >= resp.PageCount || len(resp.Books) == 0 {
			break
		}
		page++
	}
	return books, nil
}

// get fetches a URL with pacing and retries.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, false, ErrNotFound
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// getJSON fetches and JSON-decodes into v.
func (c *Client) getJSON(ctx context.Context, rawURL string, v any) error {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return err
	}
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "null" {
		return ErrNotFound
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}
