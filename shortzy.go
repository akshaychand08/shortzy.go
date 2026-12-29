// Package shortzy AdLinkFly aur uske jaisi URL shortener sites ka Go client hai.
package shortzy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// DefaultSite tab use hoti hai jab site khali ho.
const DefaultSite = "droplink.co"

const workers = 5 // ek saath kitni requests

var links = regexp.MustCompile(`https?://[^\s<>"]+`)

// Client ek shortener site aur API key ke liye.
type Client struct {
	Key  string
	Site string
	HTTP *http.Client

	Retries    int           // network error, 429 ya 5xx par kitni baar dobara
	RetryDelay time.Duration // do koshish ke beech ka gap
	Fallbacks  []Fallback    // main site fail ho to ye, isi order me
}

// Fallback doosri shortener site aur uski API key.
type Fallback struct {
	Site string
	Key  string
}

// New client banata hai. site jaise "gplinks.in".
func New(key, site string) *Client {
	site = strings.TrimPrefix(strings.TrimPrefix(site, "https://"), "http://")
	site = strings.Trim(site, "/")
	if site == "" {
		site = DefaultSite
	}
	return &Client{
		Key: key, Site: site,
		HTTP:       &http.Client{Timeout: 10 * time.Second},
		Retries:    2,
		RetryDelay: time.Second,
	}
}

// Convert link ko short karta hai. alias khali chhod sakte hain.
// Main site fail ho to Fallbacks try hote hain.
func (c *Client) Convert(ctx context.Context, long, alias string) (string, error) {
	var errs []error
	sites := append([]Fallback{{Site: c.Site, Key: c.Key}}, c.Fallbacks...)
	for _, f := range sites {
		for try := 0; ; try++ {
			short, retry, err := c.request(ctx, f, long, alias)
			if err == nil {
				return short, nil
			}
			if !retry || try >= c.Retries {
				errs = append(errs, fmt.Errorf("%s: %w", f.Site, err))
				break
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(c.RetryDelay):
			}
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	return "", errors.Join(errs...)
}

// request ek API call karta hai. retry true ho to dobara try karna theek hai.
func (c *Client) request(ctx context.Context, f Fallback, long, alias string) (short string, retry bool, err error) {
	q := url.Values{"api": {f.Key}, "url": {long}}
	if alias != "" {
		q.Set("alias", alias)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+f.Site+"/api?"+q.Encode(), nil)
	if err != nil {
		return "", false, errors.New("shortzy: galat site name")
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		// Error me API key wala URL hota hai, use hata do.
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err
		}
		return "", true, fmt.Errorf("shortzy: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500 {
		return "", true, fmt.Errorf("shortzy: HTTP %d", res.StatusCode)
	}

	var out struct {
		Status  string          `json:"status"`
		Short   string          `json:"shortenedUrl"`
		Message json.RawMessage `json:"message"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return "", false, fmt.Errorf("shortzy: HTTP %d, JSON nahi mila", res.StatusCode)
	}
	if out.Status != "success" || out.Short == "" {
		return "", false, fmt.Errorf("shortzy: %s", out.Message)
	}
	return out.Short, false, nil
}

// QuickLink API call ke bina quick link banata hai.
// Dhyan rahe: is link me aapki API key dikhti hai.
func (c *Client) QuickLink(long string) string {
	q := url.Values{"api": {c.Key}, "url": {long}}
	return "https://" + c.Site + "/st?" + q.Encode()
}

// BulkConvert kai links short karta hai, order same rehta hai.
// Jo link fail ho uski jagah original link aata hai aur error milta hai.
func (c *Client) BulkConvert(ctx context.Context, urls []string) ([]string, error) {
	out := make([]string, len(urls))
	errs := make([]error, len(urls))
	slots := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, long := range urls {
		slots <- struct{}{}
		wg.Add(1)
		go func(i int, long string) {
			defer func() { <-slots; wg.Done() }()
			short, err := c.Convert(ctx, long, "")
			if err != nil {
				short, errs[i] = long, err
			}
			out[i] = short
		}(i, long)
	}
	wg.Wait()
	return out, errors.Join(errs...)
}

// ConvertText text ke saare links ko short link se badal deta hai.
func (c *Client) ConvertText(ctx context.Context, text string) (string, error) {
	found := links.FindAllString(text, -1)
	short, err := c.BulkConvert(ctx, found)
	i := 0
	return links.ReplaceAllStringFunc(text, func(string) string {
		i++
		return short[i-1]
	}), err
}
