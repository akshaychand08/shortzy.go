package shortzy

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const ok = `{"status":"success","shortenedUrl":"https://s.io/x"}`

// server nakli shortener site banata hai.
func server(t *testing.T, h http.HandlerFunc) (*httptest.Server, *Client) {
	s := httptest.NewTLSServer(h)
	t.Cleanup(s.Close)
	c := New("key", s.URL)
	c.HTTP = s.Client()
	c.RetryDelay = 0
	return s, c
}

func TestConvert(t *testing.T) {
	_, c := server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("api") != "key" || r.URL.Query().Get("url") != "https://a.com" {
			t.Errorf("galat query: %s", r.URL.RawQuery)
		}
		io.WriteString(w, ok)
	})
	got, err := c.Convert(context.Background(), "https://a.com", "")
	if err != nil || got != "https://s.io/x" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestRetry(t *testing.T) {
	var calls atomic.Int32
	_, c := server(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		io.WriteString(w, ok)
	})
	if _, err := c.Convert(context.Background(), "https://a.com", ""); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatalf("calls = %d", calls.Load())
	}
}

func TestFallback(t *testing.T) {
	s, c := server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("api") == "key" {
			io.WriteString(w, `{"status":"error","message":"Invalid API token"}`)
			return
		}
		io.WriteString(w, ok)
	})
	c.Fallbacks = []Fallback{{Site: strings.TrimPrefix(s.URL, "https://"), Key: "backup"}}
	got, err := c.Convert(context.Background(), "https://a.com", "")
	if err != nil || got != "https://s.io/x" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestConvertTextKeepsOriginalOnError(t *testing.T) {
	_, c := server(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"error","message":"nahi"}`)
	})
	const text = "Movie: https://a.com/file done"
	got, err := c.ConvertText(context.Background(), text)
	if err == nil || got != text {
		t.Fatalf("got %q, %v", got, err)
	}
}
