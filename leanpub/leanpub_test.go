package leanpub_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/leanpub-cli/leanpub"
)

func newTestClient(ts *httptest.Server) *leanpub.Client {
	cfg := leanpub.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return leanpub.NewClient(cfg)
}

func TestGetBook_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/test-book.json" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"slug": "test-book",
			"title": "Test Book",
			"subtitle": "A subtitle",
			"url": "https://leanpub.com/test-book",
			"short_description": "A test book",
			"minimum_price": 9.99,
			"suggested_price": 19.99,
			"page_count_current": 200,
			"total_copies_sold": 500,
			"average_rating": 4.5,
			"num_ratings": 10,
			"author_string": "Jane Doe",
			"category_id": "programming"
		}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	book, err := c.GetBook(context.Background(), "test-book")
	if err != nil {
		t.Fatalf("GetBook: %v", err)
	}
	if book.Title != "Test Book" {
		t.Errorf("Title = %q, want %q", book.Title, "Test Book")
	}
	if book.MinPrice != 9.99 {
		t.Errorf("MinPrice = %v, want 9.99", book.MinPrice)
	}
	if book.Authors != "Jane Doe" {
		t.Errorf("Authors = %q, want %q", book.Authors, "Jane Doe")
	}
	if book.URL != "https://leanpub.com/test-book" {
		t.Errorf("URL = %q", book.URL)
	}
}

func TestGetBook_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.GetBook(context.Background(), "missing")
	if err != leanpub.ErrNotFound {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestSearch_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bookstore.json" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"books": [
				{"slug": "go-book", "title": "Go Programming", "author_string": "Rob Pike"},
				{"slug": "go-book-2", "title": "Advanced Go", "author_string": "Alan D."}
			],
			"total_count": 2,
			"page_count": 1,
			"current_page": 1,
			"per_page": 10
		}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	books, err := c.Search(context.Background(), "go programming", "", 10)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(books) != 2 {
		t.Fatalf("len(books) = %d, want 2", len(books))
	}
	if books[0].Title != "Go Programming" {
		t.Errorf("books[0].Title = %q", books[0].Title)
	}
	if books[1].Title != "Advanced Go" {
		t.Errorf("books[1].Title = %q", books[1].Title)
	}
}

func TestTop_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bookstore.json" {
			http.NotFound(w, r)
			return
		}
		// Ensure no search_text param for Top
		if r.URL.Query().Get("search_text") != "" {
			t.Error("Top should not send search_text param")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"books": [
				{"slug": "featured", "title": "Featured Book", "author_string": "Someone"}
			],
			"total_count": 1,
			"page_count": 1,
			"current_page": 1,
			"per_page": 10
		}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	books, err := c.Top(context.Background(), "", 10)
	if err != nil {
		t.Fatalf("Top: %v", err)
	}
	if len(books) == 0 {
		t.Fatal("Top returned empty slice")
	}
	if books[0].Title != "Featured Book" {
		t.Errorf("books[0].Title = %q", books[0].Title)
	}
}

func TestSearch_Empty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"books": [],
			"total_count": 0,
			"page_count": 0,
			"current_page": 1,
			"per_page": 10
		}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	books, err := c.Search(context.Background(), "noresults", "", 10)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(books) != 0 {
		t.Errorf("expected empty slice, got %d books", len(books))
	}
}

func TestCategories(t *testing.T) {
	// Categories needs no HTTP server.
	cfg := leanpub.DefaultConfig()
	cfg.Rate = 0
	c := leanpub.NewClient(cfg)

	cats := c.Categories()
	if len(cats) != 10 {
		t.Fatalf("len(cats) = %d, want 10", len(cats))
	}
	if cats[0].ID != "programming" {
		t.Errorf("cats[0].ID = %q, want %q", cats[0].ID, "programming")
	}
}

func TestRetry_503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"slug": "retry-book",
			"title": "Retry Book",
			"author_string": "Test Author",
			"minimum_price": 0.0,
			"suggested_price": 5.0
		}`))
	}))
	defer srv.Close()

	cfg := leanpub.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 3
	c := leanpub.NewClient(cfg)

	start := time.Now()
	book, err := c.GetBook(context.Background(), "retry-book")
	if err != nil {
		t.Fatalf("GetBook: %v", err)
	}
	if book.Title != "Retry Book" {
		t.Errorf("Title = %q", book.Title)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestUserAgent(t *testing.T) {
	var ua string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"slug": "ua-book",
			"title": "UA Book",
			"author_string": "Test"
		}`))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.GetBook(context.Background(), "ua-book")
	if err != nil {
		t.Fatalf("GetBook: %v", err)
	}
	if ua == "" {
		t.Error("User-Agent header was empty")
	}
}
